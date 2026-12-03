package main

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"
)

const (
	releaseListURL     = "https://api.github.com/repos/iamcheyan/trn-cli/releases"
	releaseDownloadURL = "https://github.com/iamcheyan/trn-cli/releases/download/"
	maxUpdateSize      = 128 << 20
)

var releaseVersion = regexp.MustCompile(`^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)(?:-go)?$`)

type updateAsset struct {
	Name string `json:"name"`
	Size int64  `json:"size"`
}

type updateRelease struct {
	Tag    string        `json:"tag_name"`
	Draft  bool          `json:"draft"`
	Assets []updateAsset `json:"assets"`
}

type updater struct {
	client               *http.Client
	listURL, downloadURL string
	platform, arch       string
	out                  io.Writer
	confirm              func(string) (bool, error)
}

func runUpdate(args []string) error {
	fs := flag.NewFlagSet("trn update", flag.ContinueOnError)
	check := fs.Bool("check", false, "仅检查新版，不下载或安装")
	fs.Usage = func() {
		fmt.Fprintln(fs.Output(), "用法：trn update [--check]\n从项目的 GitHub Releases 下载并校验新版。")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if fs.NArg() != 0 {
		return errors.New("用法：trn update [--check]")
	}
	client := &http.Client{Timeout: 3 * time.Minute, CheckRedirect: updateRedirect}
	u := updater{client: client, listURL: releaseListURL, downloadURL: releaseDownloadURL, platform: runtime.GOOS, arch: runtime.GOARCH, out: os.Stdout, confirm: confirmUpdate}
	return u.run(version, *check, os.Executable)
}

func confirmUpdate(tag string) (accepted bool, err error) {
	lang := currentUILanguage()
	err = terminalMenu("update", func(pick menuPicker) error {
		install := settingsText(lang, "installUpdate") + " " + tag
		choice, err := pick(install+"?", lang, []string{settingsText(lang, "back"), install}, 0)
		accepted = choice == 1
		return err
	})
	return accepted, err
}

func updateRedirect(req *http.Request, via []*http.Request) error {
	host := req.URL.Host
	if len(via) >= 5 || req.URL.Scheme != "https" || req.URL.User != nil ||
		(host != "github.com" && host != "release-assets.githubusercontent.com" && host != "objects.githubusercontent.com") {
		return errors.New("拒绝非 GitHub 发布下载重定向")
	}
	return nil
}

func parseUpdateVersion(s string) ([3]uint64, bool) {
	var v [3]uint64
	parts := releaseVersion.FindStringSubmatch(s)
	if parts == nil {
		return v, false
	}
	for i := range v {
		n, err := strconv.ParseUint(parts[i+1], 10, 64)
		if err != nil {
			return v, false
		}
		v[i] = n
	}
	return v, true
}

func newerVersion(a, b [3]uint64) bool {
	for i := range a {
		if a[i] != b[i] {
			return a[i] > b[i]
		}
	}
	return false
}

func newestRelease(current string, releases []updateRelease) (updateRelease, error) {
	best, ok := parseUpdateVersion(current)
	if !ok {
		return updateRelease{}, fmt.Errorf("当前版本 %q 不是带版本号的发布构建，请从 GitHub Releases 安装", current)
	}
	var found updateRelease
	for _, r := range releases {
		if r.Draft || !strings.HasPrefix(r.Tag, "v") {
			continue
		}
		v, ok := parseUpdateVersion(r.Tag[1:])
		// Prefer the canonical tag over a legacy alias of the same new version.
		if ok && (newerVersion(v, best) || (v == best && strings.HasSuffix(found.Tag, "-go") && !strings.HasSuffix(r.Tag, "-go"))) {
			best, found = v, r
		}
	}
	return found, nil
}

func updateNames(platform, arch string) (archive, sum, exe string, err error) {
	if (platform != "linux" && platform != "darwin" && platform != "windows") || (arch != "amd64" && arch != "arm64") {
		return "", "", "", fmt.Errorf("GitHub Releases 未提供 %s/%s 安装包", platform, arch)
	}
	base := "trn-" + platform + "-" + arch
	if platform == "windows" {
		return base + ".zip", base + ".SHA256SUMS", "trn.exe", nil
	}
	return base + ".tar.gz", base + ".SHA256SUMS", "trn", nil
}

func (u updater) get(address, accept string, limit int64) ([]byte, error) {
	req, err := http.NewRequest(http.MethodGet, address, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", accept)
	resp, err := u.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("无法访问 GitHub：%w", withoutUpdateURL(err))
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		if resp.StatusCode == http.StatusTooManyRequests || (resp.StatusCode == http.StatusForbidden && resp.Header.Get("X-RateLimit-Remaining") == "0") {
			return nil, fmt.Errorf("GitHub API 请求受限（HTTP %d），请稍后重试", resp.StatusCode)
		}
		return nil, fmt.Errorf("GitHub 返回 HTTP %d", resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > limit {
		return nil, errors.New("GitHub 返回的文件超过大小限制")
	}
	return data, nil
}

// Avoid echoing signed release-CDN query parameters in error messages.
func withoutUpdateURL(err error) error {
	var e *url.Error
	if errors.As(err, &e) {
		return e.Err
	}
	return err
}

func (u updater) releases() ([]updateRelease, error) {
	const pageSize = 100
	var releases []updateRelease
	for page := 1; page <= 10; page++ {
		data, err := u.get(fmt.Sprintf("%s?per_page=%d&page=%d", u.listURL, pageSize, page), "application/vnd.github+json", 16<<20)
		if err != nil {
			return nil, err
		}
		var batch []updateRelease
		if err := json.Unmarshal(data, &batch); err != nil {
			return nil, fmt.Errorf("无法读取 GitHub 发布列表：%w", err)
		}
		releases = append(releases, batch...)
		if len(batch) < pageSize {
			return releases, nil
		}
	}
	return nil, errors.New("GitHub 发布列表超出查询范围")
}

func (u updater) run(current string, check bool, executable func() (string, error)) error {
	if _, err := newestRelease(current, nil); err != nil {
		return err
	}
	archive, sum, entry, err := updateNames(u.platform, u.arch)
	if err != nil {
		return err
	}
	releases, err := u.releases()
	if err != nil {
		return err
	}
	r, err := newestRelease(current, releases)
	if err != nil {
		return err
	}
	if r.Tag == "" {
		fmt.Fprintf(u.out, "当前版本 %s，GitHub 没有更高的版本。\n", current)
		return nil
	}
	sizes := map[string]int64{}
	for _, asset := range r.Assets {
		sizes[asset.Name] = asset.Size
	}
	if !strings.HasSuffix(r.Tag, "-go") || sizes[archive] == 0 {
		prefix := "trn-" + strings.TrimSuffix(r.Tag[1:], "-go") + "-"
		archive = strings.Replace(archive, "trn-", prefix, 1)
		sum = strings.Replace(sum, "trn-", prefix, 1)
	}
	if sizes[archive] <= 0 || sizes[archive] > maxUpdateSize || sizes[sum] <= 0 || sizes[sum] > 4096 {
		return fmt.Errorf("%s 缺少有效的 %s 或对应的 SHA-256 文件，未修改当前程序", r.Tag, archive)
	}
	if check {
		fmt.Fprintf(u.out, "当前版本 %s，可更新至 %s；运行 trn update 安装。\n", current, r.Tag[1:])
		return nil
	}
	if u.confirm != nil {
		accepted, err := u.confirm(r.Tag)
		if err != nil || !accepted {
			return err
		}
	}
	path, err := executable()
	if err != nil {
		return err
	}
	path, err = filepath.EvalSymlinks(path)
	if err != nil {
		return fmt.Errorf("无法找到当前可执行文件：%w", err)
	}
	old, err := os.Stat(path)
	if err != nil {
		return err
	}
	if !old.Mode().IsRegular() || old.Mode()&(os.ModeSetuid|os.ModeSetgid) != 0 {
		return errors.New("当前可执行文件不是普通文件或设置了特殊权限，请手动更新")
	}
	// A private staging directory on the same filesystem also checks write access
	// before any archive download. Nothing is unpacked over the installation.
	stage, err := os.MkdirTemp(filepath.Dir(path), ".trn-update-*")
	if err != nil {
		return fmt.Errorf("无法写入安装目录，请使用有写权限的安装位置或手动更新：%w", err)
	}
	keepStage := false
	defer func() {
		if !keepStage {
			_ = os.RemoveAll(stage)
		}
	}()
	base := u.downloadURL + r.Tag + "/"
	fmt.Fprintf(u.out, "从 GitHub 下载 %s（%s）……\n", r.Tag, archive)
	checksum, err := u.get(base+sum, "application/octet-stream", 4096)
	if err != nil {
		return err
	}
	digest, err := updateChecksum(checksum, archive)
	if err != nil {
		return err
	}
	data, err := u.get(base+archive, "application/octet-stream", sizes[archive])
	if err != nil {
		return err
	}
	if int64(len(data)) != sizes[archive] || sha256.Sum256(data) != digest {
		return errors.New("安装包大小或 SHA-256 校验失败，未修改当前程序")
	}
	candidate := filepath.Join(stage, entry)
	if err := stageUpdate(candidate, entry, u.platform, data, old.Mode()); err != nil {
		return err
	}
	latest, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if !os.SameFile(old, latest) || old.Mode() != latest.Mode() {
		return errors.New("安装文件在更新期间已改变，请重试")
	}
	backup, err := replaceUpdate(path, candidate, stage)
	if backup != "" {
		keepStage = true
		if err == nil {
			fmt.Fprintf(u.out, "旧程序退出后可删除备份：%s\n", backup)
		}
	}
	if err != nil {
		return fmt.Errorf("无法替换当前程序：%w", err)
	}
	fmt.Fprintf(u.out, "已从 %s 更新至 %s。\n", current, r.Tag[1:])
	return nil
}

func updateChecksum(data []byte, archive string) ([sha256.Size]byte, error) {
	var digest [sha256.Size]byte
	fields := strings.Fields(string(data))
	if len(fields) != 2 || strings.TrimPrefix(fields[1], "*") != archive || len(fields[0]) != hex.EncodedLen(len(digest)) {
		return digest, errors.New("SHA-256 文件与安装包不匹配")
	}
	if _, err := hex.Decode(digest[:], []byte(fields[0])); err != nil {
		return digest, errors.New("SHA-256 文件格式无效")
	}
	return digest, nil
}

func stageUpdate(path, name, platform string, archive []byte, mode os.FileMode) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	defer f.Close()
	if err := unpackUpdate(f, platform, name, archive); err != nil {
		return fmt.Errorf("安装包无效，未修改当前程序：%w", err)
	}
	if platform != "windows" {
		if err := f.Chmod(mode.Perm() | 0100); err != nil {
			return err
		}
	}
	if err := f.Sync(); err != nil {
		return err
	}
	return f.Close()
}

func unpackUpdate(out io.Writer, platform, name string, archive []byte) error {
	if platform == "windows" {
		z, err := zip.NewReader(bytes.NewReader(archive), int64(len(archive)))
		if err != nil {
			return err
		}
		if len(z.File) != 1 || z.File[0].Name != name || !z.File[0].Mode().IsRegular() || z.File[0].UncompressedSize64 == 0 || z.File[0].UncompressedSize64 > maxUpdateSize {
			return errors.New("ZIP 中应只有一个普通 trn.exe 文件")
		}
		entry := z.File[0]
		r, err := entry.Open()
		if err != nil {
			return err
		}
		defer r.Close()
		n, err := io.Copy(out, io.LimitReader(r, int64(entry.UncompressedSize64)+1))
		if err != nil {
			return err
		}
		if uint64(n) != entry.UncompressedSize64 {
			return errors.New("ZIP 解压大小不匹配")
		}
		return nil
	}
	gz, err := gzip.NewReader(bytes.NewReader(archive))
	if err != nil {
		return err
	}
	defer gz.Close()
	r := tar.NewReader(gz)
	header, err := r.Next()
	if err != nil {
		return err
	}
	if header.Name != name || header.Typeflag != tar.TypeReg || header.Size <= 0 || header.Size > maxUpdateSize {
		return errors.New("tar.gz 中应只有一个普通 trn 文件")
	}
	if _, err := io.Copy(out, r); err != nil {
		return err
	}
	if _, err := r.Next(); !errors.Is(err, io.EOF) {
		return errors.New("tar.gz 中出现额外文件或无效数据")
	}
	// Advance gzip to EOF to verify its trailer, allowing only bounded tar padding.
	if n, err := io.Copy(io.Discard, io.LimitReader(gz, 64<<10)); err != nil || n >= 64<<10 {
		return errors.New("tar.gz 尾部无效")
	}
	return nil
}
