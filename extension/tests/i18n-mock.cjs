const assert = require('node:assert/strict');
const { readFileSync } = require('node:fs');
const { join } = require('node:path');

const locales = { en: 'en', ja: 'ja', zh_CN: 'zh-CN' };
const catalogs = Object.fromEntries(Object.keys(locales).map((locale) => [locale,
  JSON.parse(readFileSync(join(__dirname, '..', '_locales', locale, 'messages.json'), 'utf8')),
]));

function i18n(locale) {
  return {
    getMessage(key, values = []) {
      const entry = catalogs[locale][key];
      assert.ok(entry?.message, `Missing ${locale} message: ${key}`);
      return entry.message.replace(/\$(\w+)\$/g, (_, name) => {
        const placeholder = entry.placeholders?.[name.toLowerCase()];
        assert.match(placeholder?.content ?? '', /^\$[1-9]$/);
        const value = values[Number(placeholder.content.slice(1)) - 1];
        assert.equal(typeof value, 'string', `Missing string substitution for ${key}.${name}`);
        return value;
      });
    },
  };
}

module.exports = { catalogs, i18n, locales };
