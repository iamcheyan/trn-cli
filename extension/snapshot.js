globalThis.TrnSnapshot = (() => {
  const blocks = 'p,li,dt,dd,h1,h2,h3,h4,h5,h6,blockquote,pre,figcaption,caption,td,th,div';
  const excluded = 'form,input,textarea,select,option,button,label,output,script,style,noscript,template,' +
    'iframe,svg,canvas,nav,dialog,[contenteditable]:not([contenteditable="false" i]),[role="textbox"],' +
    '[role="combobox"],[role="searchbox"],[hidden],[inert],[aria-hidden="true" i]';
  const clipOverflow = /^(auto|scroll|hidden|clip|overlay)$/;
  const maxBlockUnits = 16384;

  function visibleStyle(element) {
    for (let el = element; el; el = el.parentElement) {
      const style = getComputedStyle(el);
      if (el.matches(excluded) || style.display === 'none' || style.visibility !== 'visible' ||
          style.contentVisibility === 'hidden' || Number(style.opacity) === 0) return false;
    }
    return true;
  }

  function clippingBox(element) {
    const doc = document.documentElement;
    const viewport = window.visualViewport;
    const left = viewport?.offsetLeft ?? 0;
    const top = viewport?.offsetTop ?? 0;
    const box = {
      left, top,
      right: Math.min(doc.clientWidth, left + (viewport?.width ?? doc.clientWidth)),
      bottom: Math.min(doc.clientHeight, top + (viewport?.height ?? doc.clientHeight)),
    };
    for (let el = element; el && el !== doc; el = el.parentElement) {
      const { overflowX, overflowY } = getComputedStyle(el);
      const clipX = clipOverflow.test(overflowX);
      const clipY = clipOverflow.test(overflowY);
      if (!clipX && !clipY) continue;
      const rect = el.getBoundingClientRect();
      const scaleX = el.offsetWidth ? rect.width / el.offsetWidth : 1;
      const scaleY = el.offsetHeight ? rect.height / el.offsetHeight : 1;
      const x = rect.left + el.clientLeft * scaleX;
      const y = rect.top + el.clientTop * scaleY;
      if (clipX) {
        box.left = Math.max(box.left, x);
        box.right = Math.min(box.right, x + el.clientWidth * scaleX);
      }
      if (clipY) {
        box.top = Math.max(box.top, y);
        box.bottom = Math.min(box.bottom, y + el.clientHeight * scaleY);
      }
    }
    return box;
  }

  function overlaps(rect, box) {
    return rect.left < box.right && rect.right > box.left && rect.top < box.bottom && rect.bottom > box.top;
  }

  function readBlock(block, owned) {
    if (document.designMode === 'on' || !block.isConnected || block.isContentEditable ||
        !visibleStyle(block) || owned.has(block)) return null;
    // Walk rendered text only. Keep offsets into the original nodes for accurate range geometry.
    const walker = document.createTreeWalker(block, NodeFilter.SHOW_ELEMENT | NodeFilter.SHOW_TEXT, {
      acceptNode(node) {
        if (node.nodeType === Node.TEXT_NODE) return NodeFilter.FILTER_ACCEPT;
        if (owned.has(node) || node.matches(excluded) || !visibleStyle(node)) return NodeFilter.FILTER_REJECT;
        return node.tagName === 'BR' ? NodeFilter.FILTER_ACCEPT : NodeFilter.FILTER_SKIP;
      },
    });
    const parts = [];
    let raw = '';
    for (let node; (node = walker.nextNode());) {
      if (node.nodeType !== Node.TEXT_NODE) {
        raw += '\n';
      } else if (node.length) {
        if (raw.length + node.length > maxBlockUnits) return null;
        parts.push({ node, start: raw.length, end: raw.length + node.length });
        raw += node.data;
      }
      if (raw.length > maxBlockUnits) return null;
    }
    return { raw, parts };
  }

  function rectsFor(parts, start, end, owned) {
    const visibleRects = [];
    const boxes = new Map();
    for (const part of parts) {
      if (part.end <= start || part.start >= end) continue;
      const from = Math.max(start, part.start) - part.start;
      const to = Math.min(end, part.end) - part.start;
      if (!part.node.data.slice(from, to).trim()) continue;
      const parent = part.node.parentElement;
      let box = boxes.get(parent);
      if (!box) boxes.set(parent, box = clippingBox(parent));
      const range = document.createRange();
      range.setStart(part.node, from);
      range.setEnd(part.node, to);
      let hasRect = false;
      for (const rect of range.getClientRects()) {
        if (rect.width <= 0 || rect.height <= 0) continue;
        hasRect = true;
        if (rect.left < box.left - .5 || rect.right > box.right + .5 ||
            rect.top < box.top - .5 || rect.bottom > box.bottom + .5) return null;
        // Sample multiple points per text line to reject common sticky overlays and modals.
        for (const fraction of [.1, .5, .9]) {
          const hit = document.elementsFromPoint(rect.left + rect.width * fraction, (rect.top + rect.bottom) / 2)
            .find((el) => !owned.has(el));
          if (!hit || (hit !== parent && !hit.contains(parent))) return null;
        }
        visibleRects.push(rect);
      }
      if (!hasRect) return null;
    }
    return visibleRects.length ? visibleRects : null;
  }

  function units(raw, mode) {
    if (mode === 'paragraph') return [{ index: 0, segment: raw }];
    if (typeof Intl.Segmenter === 'function') return new Intl.Segmenter(undefined, { granularity: 'sentence' }).segment(raw);
    return Array.from(raw.matchAll(/[^.!?。！？\n]+[.!?。！？]*|[.!?。！？]+/gu), (match) => ({
      index: match.index,
      segment: match[0],
    }));
  }

  function capture(settings, maxChars, owned) {
    const found = [];
    let count = 0;
    const root = document.documentElement;
    const viewport = clippingBox(root);
    for (const block of document.querySelectorAll(blocks)) {
      const rect = block.getBoundingClientRect();
      if (owned.has(block) || !overlaps(rect, viewport) || !overlaps(rect, clippingBox(block)) ||
          block.querySelector(blocks)) continue;
      const data = readBlock(block, owned);
      if (!data) continue;
      for (const { index, segment } of units(data.raw, settings.mode)) {
        const text = segment.trim();
        if (!text) continue;
        const length = Array.from(text).length;
        if (length > maxChars) continue;
        const start = index + segment.length - segment.trimStart().length;
        const end = start + text.length;
        const rects = rectsFor(data.parts, start, end, owned);
        if (!rects) continue;
        if (found.length >= 20 || count + length > 8000) return { found, limited: true };
        found.push({ block, raw: data.raw, start, end, text, rects });
        count += length;
      }
    }
    return { found, limited: false };
  }

  function locate(entry, owned) {
    const data = readBlock(entry.block, owned);
    if (!data || data.raw !== entry.raw) return { changed: true, rects: null };
    return { changed: false, rects: rectsFor(data.parts, entry.start, entry.end, owned) };
  }

  return { capture, locate };
})();
