package main

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/gofrs/flock"
)

// Keep the lock file outside the cache directory so runtime replacement does
// not detach a held lock from future callers. The OS releases it on interruption.
func lockCache(root string) (func(), error) {
	if err := os.MkdirAll(filepath.Dir(root), 0700); err != nil {
		return nil, err
	}
	lock := flock.New(root + ".lock")
	if err := lock.Lock(); err != nil {
		return nil, err
	}
	return func() { _ = lock.Unlock() }, nil
}

const llamaVersion = "b12855"

type runtimeAsset struct {
	name, url, sha256 string
	size              int64
	zip               bool
}

var llamaAssets = map[string]runtimeAsset{
	"linux/amd64":   {"llama-b12855-bin-ubuntu-x64.tar.gz", "https://github.com/ggml-org/llama.cpp/releases/download/b12855/llama-b12855-bin-ubuntu-x64.tar.gz", "597cf9741864b0290ec966aa79787b31581f157e12b6d0bf38c39272ff1dd900", 23598477, false},
	"linux/arm64":   {"llama-b12855-bin-ubuntu-arm64.tar.gz", "https://github.com/ggml-org/llama.cpp/releases/download/b12855/llama-b12855-bin-ubuntu-arm64.tar.gz", "ea176e8102943465161a3550230165873ab4b5c61cc756f754eabecd22245f20", 19139117, false},
	"darwin/amd64":  {"llama-b12855-bin-macos-x64.tar.gz", "https://github.com/ggml-org/llama.cpp/releases/download/b12855/llama-b12855-bin-macos-x64.tar.gz", "3a19046d41a816e5e12881700e389eecbd41c3bcddfb0eb38689ec09b00db7c5", 12700222, false},
	"darwin/arm64":  {"llama-b12855-bin-macos-arm64.tar.gz", "https://github.com/ggml-org/llama.cpp/releases/download/b12855/llama-b12855-bin-macos-arm64.tar.gz", "46161f3ca4fa64a0327815380b2d49b514051352971f88befb582873118cffce", 16968094, false},
	"windows/amd64": {"llama-b12855-bin-win-cpu-x64.zip", "https://github.com/ggml-org/llama.cpp/releases/download/b12855/llama-b12855-bin-win-cpu-x64.zip", "1779f4a2536035a2e0e83d8c405705dc335e656962da28ad0e2696563c4d9959", 25421182, true},
	"windows/arm64": {"llama-b12855-bin-win-cpu-arm64.zip", "https://github.com/ggml-org/llama.cpp/releases/download/b12855/llama-b12855-bin-win-cpu-arm64.zip", "07597ba149729a83494a765c9f4b6ea786bfca18e3932b6f396a6eb5f0073d82", 13445574, true},
}

func runtimeCacheRoot() string {
	if p := os.Getenv("TRN_RUNTIME_DIR"); p != "" {
		return p
	}
	if runtime.GOOS == "windows" && os.Getenv("LOCALAPPDATA") != "" {
		return filepath.Join(os.Getenv("LOCALAPPDATA"), "trn", "runtime", llamaVersion)
	}
	return filepath.Join(filepath.Dir(cacheRoot()), "runtime", llamaVersion, runtime.GOOS+"-"+runtime.GOARCH)
}

func ensureRuntime() (string, error) {
	if override := os.Getenv("TRN_LLAMA_SERVER"); override != "" {
		if filepath.IsAbs(override) {
			if st, err := os.Stat(override); err == nil && !st.IsDir() {
				return override, nil
			}
		}
		if path, err := exec.LookPath(override); err == nil {
			return path, nil
		}
		return "", uiError("TRN_LLAMA_SERVER 指向的程序不存在：%s",
			"TRN_LLAMA_SERVER が指す実行ファイルが見つかりません：%s",
			"Executable specified by TRN_LLAMA_SERVER was not found: %s", override)
	}
	asset, ok := llamaAssets[runtime.GOOS+"/"+runtime.GOARCH]
	if !ok {
		return "", uiError("暂不支持自动准备 llama.cpp：%s/%s",
			"llama.cpp の自動セットアップには対応していません：%s/%s",
			"Automatic llama.cpp setup is not supported on %s/%s", runtime.GOOS, runtime.GOARCH)
	}
	root, err := filepath.Abs(runtimeCacheRoot())
	if err != nil {
		return "", err
	}
	unlock, err := lockCache(root)
	if err != nil {
		return "", err
	}
	defer unlock()
	if path := findServer(root); path != "" {
		return path, nil
	}
	fmt.Fprintf(os.Stderr, uiText("首次运行正在下载并校验本机推理运行时（约 %.1f MB）……\n",
		"初回実行のため、ローカル推論ランタイムをダウンロードして検証しています（約 %.1f MB）…\n",
		"Downloading and verifying the local inference runtime for first use (about %.1f MB)...\n"), float64(asset.size)/1e6)
	archive := filepath.Join(root, asset.name)
	if err := downloadVerified(asset.url, archive, asset.size, asset.sha256); err != nil {
		return "", err
	}
	tmp := root + ".extracting"
	_ = os.RemoveAll(tmp)
	if err := os.MkdirAll(tmp, 0700); err != nil {
		return "", err
	}
	if asset.zip {
		err = extractZip(archive, tmp)
	} else {
		err = extractTarGz(archive, tmp)
	}
	if err != nil {
		_ = os.RemoveAll(tmp)
		return "", uiError("解压 llama.cpp 运行时失败：%w", "llama.cpp ランタイムの展開に失敗しました：%w",
			"Failed to extract the llama.cpp runtime: %w", err)
	}
	if findServer(tmp) == "" {
		_ = os.RemoveAll(tmp)
		return "", uiError("运行时压缩包中没有 llama-server", "ランタイムのアーカイブに llama-server が含まれていません",
			"The runtime archive does not contain llama-server")
	}
	_ = os.RemoveAll(root)
	if err := os.MkdirAll(filepath.Dir(root), 0700); err != nil {
		_ = os.RemoveAll(tmp)
		return "", err
	}
	if err := os.Rename(tmp, root); err != nil {
		_ = os.RemoveAll(tmp)
		return "", err
	}
	path := findServer(root)
	if path == "" {
		return "", uiError("已安装的运行时中找不到 llama-server", "インストール済みのランタイムに llama-server が見つかりません",
			"llama-server was not found in the installed runtime")
	}
	return path, nil
}

func findServer(root string) string {
	name := "llama-server"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	var found string
	_ = filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil || found != "" || d.IsDir() || d.Type()&os.ModeSymlink != 0 {
			return nil
		}
		if d.Name() == name {
			found = path
		}
		return nil
	})
	return found
}

func extractTarGz(archive, root string) error {
	file, err := os.Open(archive)
	if err != nil {
		return err
	}
	defer file.Close()
	gz, err := gzip.NewReader(file)
	if err != nil {
		return err
	}
	defer gz.Close()
	tr := tar.NewReader(gz)
	total := int64(0)
	for {
		h, err := tr.Next()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		dst, err := safeArchivePath(root, h.Name)
		if err != nil {
			return err
		}
		switch h.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(dst, 0700); err != nil {
				return err
			}
		case tar.TypeReg, tar.TypeRegA:
			total += h.Size
			if total > 512<<20 {
				return runtimeExtractionLimitError()
			}
			if err := writeArchiveFile(dst, tr, h.FileInfo().Mode()); err != nil {
				return err
			}
		case tar.TypeSymlink:
			if err := writeArchiveSymlink(root, dst, h.Linkname); err != nil {
				return err
			}
		}
	}
}

func extractZip(archive, root string) error {
	zr, err := zip.OpenReader(archive)
	if err != nil {
		return err
	}
	defer zr.Close()
	var total int64
	for _, f := range zr.File {
		dst, err := safeArchivePath(root, f.Name)
		if err != nil {
			return err
		}
		mode := f.Mode()
		if f.FileInfo().IsDir() {
			if err := os.MkdirAll(dst, 0700); err != nil {
				return err
			}
			continue
		}
		r, err := f.Open()
		if err != nil {
			return err
		}
		if mode&os.ModeSymlink != 0 {
			link, readErr := io.ReadAll(io.LimitReader(r, 4096))
			closeErr := r.Close()
			if readErr != nil {
				return readErr
			}
			if closeErr != nil {
				return closeErr
			}
			if err := writeArchiveSymlink(root, dst, string(link)); err != nil {
				return err
			}
			continue
		}
		total += int64(f.UncompressedSize64)
		if total > 512<<20 {
			r.Close()
			return runtimeExtractionLimitError()
		}
		err = writeArchiveFile(dst, r, mode)
		closeErr := r.Close()
		if err != nil {
			return err
		}
		if closeErr != nil {
			return closeErr
		}
	}
	return nil
}

func runtimeExtractionLimitError() error {
	return uiError("运行时解压体积超过限制", "ランタイムの展開後のサイズが上限を超えています",
		"The extracted runtime exceeds the size limit")
}

func safeArchivePath(root, name string) (string, error) {
	if filepath.IsAbs(name) {
		return "", uiError("压缩包包含绝对路径", "アーカイブに絶対パスが含まれています",
			"The archive contains an absolute path")
	}
	base, err := filepath.Abs(root)
	if err != nil {
		return "", err
	}
	dst, err := filepath.Abs(filepath.Join(root, filepath.FromSlash(name)))
	if err != nil {
		return "", err
	}
	rel, err := filepath.Rel(base, dst)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", uiError("压缩包路径越界", "アーカイブ内のパスが展開先の外を指しています",
			"An archive path points outside the extraction directory")
	}
	return dst, nil
}

func writeArchiveFile(path string, src io.Reader, mode os.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, mode.Perm()&0755)
	if err != nil {
		return err
	}
	_, copyErr := io.Copy(f, src)
	closeErr := f.Close()
	if copyErr != nil {
		return copyErr
	}
	return closeErr
}

func writeArchiveSymlink(root, path, target string) error {
	if filepath.IsAbs(target) {
		return uiError("运行时压缩包包含绝对符号链接", "ランタイムのアーカイブに絶対パスを指すシンボリックリンクが含まれています",
			"The runtime archive contains a symbolic link with an absolute target")
	}
	joined := filepath.Clean(filepath.Join(filepath.Dir(path), filepath.FromSlash(target)))
	base, err := filepath.Abs(root)
	if err != nil {
		return err
	}
	full, err := filepath.Abs(joined)
	if err != nil {
		return err
	}
	rel, err := filepath.Rel(base, full)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return uiError("运行时符号链接越界", "ランタイムのシンボリックリンクが展開先の外を指しています",
			"A runtime symbolic link points outside the extraction directory")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	_ = os.Remove(path)
	return os.Symlink(target, path)
}

type progressWriter struct {
	file             *os.File
	name             string
	done, size, last int64
}

func (w *progressWriter) Write(p []byte) (int, error) {
	n, err := w.file.Write(p)
	w.done += int64(n)
	if w.done-w.last >= 16<<20 || w.done == w.size {
		percent := int64(100)
		if w.size > 0 {
			percent = w.done * 100 / w.size
		}
		fmt.Fprintf(os.Stderr, uiText("\r下载 %s：%3d%%", "\r%s をダウンロード中：%3d%%", "\rDownloading %s: %3d%%"), w.name, percent)
		w.last = w.done
	}
	return n, err
}

func downloadVerified(url, destination string, size int64, digest string) error {
	if fileMatches(destination, size, digest) {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(destination), 0700); err != nil {
		return err
	}
	part := destination + ".part"
	f, err := os.OpenFile(part, os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return err
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return err
	}
	offset := st.Size()
	if offset >= size {
		if fileMatches(part, size, digest) {
			if err := f.Close(); err != nil {
				return err
			}
			return os.Rename(part, destination)
		}
		if err := f.Truncate(0); err != nil {
			return err
		}
		offset = 0
	}
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return err
	}
	if offset > 0 {
		req.Header.Set("Range", fmt.Sprintf("bytes=%d-", offset))
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return uiError("下载请求失败；请检查网络连接后重试", "ダウンロードのリクエストに失敗しました。ネットワーク接続を確認して再試行してください",
			"Download request failed. Check your network connection and try again")
	}
	defer resp.Body.Close()
	switch resp.StatusCode {
	case http.StatusOK:
		if offset > 0 {
			if err := f.Truncate(0); err != nil {
				return err
			}
			offset = 0
		}
	case http.StatusPartialContent:
		want := fmt.Sprintf("bytes %d-%d/%d", offset, size-1, size)
		if resp.Header.Get("Content-Range") != want {
			return uiError("下载服务器返回了错误的字节范围", "ダウンロードサーバーから誤ったバイト範囲が返されました",
				"The download server returned an incorrect byte range")
		}
	case http.StatusRequestedRangeNotSatisfiable:
		if err := f.Truncate(0); err != nil {
			return err
		}
		return uiError("服务器拒绝续传；请重新运行命令以完整下载", "サーバーがダウンロードの再開を拒否しました。コマンドを再実行して最初からダウンロードしてください",
			"The server refused to resume the download. Rerun the command to download from the beginning")
	default:
		return uiError("下载失败：HTTP %d", "ダウンロードに失敗しました：HTTP %d", "Download failed: HTTP %d", resp.StatusCode)
	}
	if _, err = f.Seek(offset, io.SeekStart); err != nil {
		resp.Body.Close()
		f.Close()
		return err
	}
	fmt.Fprintf(os.Stderr, uiText("下载 %s（%.2f GB），首次运行需要联网……\n",
		"%s（%.2f GB）をダウンロードしています。初回実行時はインターネット接続が必要です…\n",
		"Downloading %s (%.2f GB). An internet connection is required on first use...\n"), filepath.Base(destination), float64(size)/1e9)
	w := &progressWriter{file: f, name: filepath.Base(destination), done: offset, size: size, last: offset}
	_, copyErr := io.Copy(w, io.LimitReader(resp.Body, size-offset+1))
	bodyErr := resp.Body.Close()
	syncErr := f.Sync()
	closeErr := f.Close()
	for _, e := range []error{copyErr, bodyErr, syncErr, closeErr} {
		if e != nil {
			return e
		}
	}
	fmt.Fprintln(os.Stderr)
	if w.done < size {
		return uiError("%s 下载不完整；请重试以续传", "%s のダウンロードが完了していません。再試行すると続きから再開できます",
			"The download of %s is incomplete. Retry to resume", filepath.Base(destination))
	}
	if !fileMatches(part, size, digest) {
		_ = os.Remove(part)
		return uiError("%s 的大小或 SHA-256 校验失败，已删除错误文件", "%s のサイズまたは SHA-256 が一致しなかったため、ファイルを削除しました",
			"The size or SHA-256 check failed for %s. The invalid file was deleted", filepath.Base(destination))
	}
	return os.Rename(part, destination)
}

func fileMatches(path string, size int64, digest string) bool {
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil || st.Size() != size {
		return false
	}
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return false
	}
	return hex.EncodeToString(h.Sum(nil)) == digest
}

func runtimeLibraryEnv(dir string) []string {
	key := ""
	switch runtime.GOOS {
	case "linux":
		key = "LD_LIBRARY_PATH"
	case "darwin":
		key = "DYLD_LIBRARY_PATH"
	case "windows":
		key = "PATH"
	}
	if key == "" {
		return nil
	}
	return []string{key + "=" + dir + string(os.PathListSeparator) + os.Getenv(key)}
}
