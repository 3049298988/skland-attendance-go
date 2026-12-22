package netutil

import (
	"crypto/tls"
	"crypto/x509"
	"os"
	"path/filepath"
	"strings"
)

// caSearchDirs 是自动探测系统 CA 证书的候选目录，覆盖 Android 与常见 Linux 发行版。
// 顺序上把 Android 用户添加的证书（代理根证书常装在这里）放在前面。
var caSearchDirs = []string{
	// Android：用户手动安装的证书（代理 MITM 根证书通常在这里）
	"/data/misc/user/0/cacerts-added",
	"/data/misc/keychain/cacerts-added",
	// Android：系统证书（实测 MT 管理器环境证书在此，PEM 格式）
	"/system/etc/security/cacerts",
	"/apex/com.android.conscrypt/cacerts",
	"/system/etc/security/cacerts_google",
	// Android：部分环境把系统证书映射到这里
	"/etc/security/cacerts",
	// 常见 Linux / 容器
	"/etc/ssl/certs",
	"/etc/pki/tls/certs",
	"/etc/ssl",
	"/usr/local/share/ca-certificates",
	"/usr/share/ca-certificates",
}

// buildCertPool 构建一个包含系统 CA 的证书池。
//
// 逻辑：
//  1. 以 Go 内置根证书池为基础（保证正常 HTTPS 可用）；
//  2. 若设置了 SSL_CERT_FILE / SSL_CERT_DIR 环境变量，则优先加载它们（标准行为）；
//  3. 再自动扫描各候选目录，把找到的证书都并入池中（兼容 Android 等无标准路径的环境）。
//
// 这样在装了代理根证书的 Android 上，程序能自动信任代理的 MITM 证书，无需手动指定。
func buildCertPool() *x509.CertPool {
	pool, err := x509.SystemCertPool()
	if err != nil || pool == nil {
		pool = x509.NewCertPool()
	}

	// 1) 环境变量显式指定的证书文件 / 目录。
	if f := os.Getenv("SSL_CERT_FILE"); f != "" {
		loadCertFile(pool, f)
	}
	if d := os.Getenv("SSL_CERT_DIR"); d != "" {
		loadCertDir(pool, d)
	}

	// 2) 自动扫描候选目录。
	for _, dir := range caSearchDirs {
		loadCertDir(pool, dir)
	}

	return pool
}

// loadCertDir 加载目录下所有证书文件（PEM/DER 都尝试）。
func loadCertDir(pool *x509.CertPool, dir string) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		// 跳过明显的非证书文件（如 openssl 的 hash 软链接目标可能重复，但重复加载无害）。
		name := e.Name()
		if strings.HasSuffix(name, ".pem") || strings.HasSuffix(name, ".crt") || strings.HasSuffix(name, ".0") || looksLikeHashCert(name) {
			loadCertFile(pool, filepath.Join(dir, name))
			continue
		}
		// 其它文件名也尝试加载（Android cacerts 文件名是纯 hash，无扩展名）。
		loadCertFile(pool, filepath.Join(dir, name))
	}
}

// looksLikeHashCert 判断文件名是否形如 Android/openssl 的证书 hash 名（如 01419da9.0）。
func looksLikeHashCert(name string) bool {
	// 形如 8 位十六进制 + ".0"
	if !strings.HasSuffix(name, ".0") {
		return false
	}
	base := strings.TrimSuffix(name, ".0")
	if len(base) != 8 {
		return false
	}
	for _, c := range base {
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')) {
			return false
		}
	}
	return true
}

// loadCertFile 加载单个证书文件，PEM 失败则尝试 DER。
func loadCertFile(pool *x509.CertPool, path string) {
	data, err := os.ReadFile(path)
	if err != nil || len(data) == 0 {
		return
	}
	// 先尝试 PEM。
	if pool.AppendCertsFromPEM(data) {
		return
	}
	// 再尝试 DER（单证书）。
	if cert, err := x509.ParseCertificate(data); err == nil {
		pool.AddCert(cert)
	}
}

// tlsConfig 返回带自动 CA 池的 TLS 配置。
func tlsConfig() *tls.Config {
	return &tls.Config{
		RootCAs: buildCertPool(),
	}
}
