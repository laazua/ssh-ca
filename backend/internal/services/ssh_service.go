package services

import (
	"bytes"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/knownhosts"
)

// SSHService SSH 操作服务
type SSHService struct {
	Timeout        time.Duration
	KnownHostsPath string
}

// NewSSHService 创建 SSH 服务
func NewSSHService(knownHostsPath string) *SSHService {
	return &SSHService{
		Timeout:        30 * time.Second,
		KnownHostsPath: knownHostsPath,
	}
}

// HostInfo 主机信息
type HostInfo struct {
	Hostname    string `json:"hostname"`
	OSType      string `json:"os_type"`
	OSVersion   string `json:"os_version"`
	PublicKey   string `json:"public_key"`
	SSHVersion  string `json:"ssh_version"`
	HasHostCert bool   `json:"has_host_cert"`
}

// SSHConfig SSH 连接配置
type SSHConfig struct {
	Host     string
	Port     int
	User     string
	Password string
	KeyPath  string
}

// ====== 输入验证 ======

var (
	validUsernameRe      = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9@._-]{0,31}$`)
	validDomainPatternRe = regexp.MustCompile(`^(\*\.)?([a-zA-Z0-9]([a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?\.)+[a-zA-Z]{2,}$`)
	validIPRe            = regexp.MustCompile(`^((25[0-5]|2[0-4]\d|[01]?\d\d?)\.){3}(25[0-5]|2[0-4]\d|[01]?\d\d?)$`)
)

// validateSSHUsername 校验 SSH 用户名（用于 principal 文件名）
func validateSSHUsername(username string) error {
	if !validUsernameRe.MatchString(username) {
		return fmt.Errorf("无效的用户名: %q（只允许字母、数字、@、.、_、-，最长32字符）", username)
	}
	return nil
}

// validateDomainPattern 校验域名模式（如 *.example.com）或 IP 地址
func validateDomainPattern(pattern string) error {
	if pattern == "" {
		return fmt.Errorf("域名模式不能为空")
	}
	if validDomainPatternRe.MatchString(pattern) || validIPRe.MatchString(pattern) {
		return nil
	}
	return fmt.Errorf("无效的域名模式: %q（只允许 *.example.com 或 IP 地址格式）", pattern)
}

// ====== 安全的远程文件写入（通过 stdin 管道，避免 shell 命令注入） ======

// writeRemoteFile 通过 SSH 会话的 stdin 写入文件内容（文本模式）
// 数据通过管道传输，避免嵌入 shell 命令
func (s *SSHService) writeRemoteFile(client *ssh.Client, remotePath, content string, mode string) error {
	return s.writeRemoteFileBytes(client, remotePath, []byte(content), mode)
}

// writeRemoteFileBytes 通过 SSH 会话的 stdin 写入文件内容（字节模式，支持二进制）
func (s *SSHService) writeRemoteFileBytes(client *ssh.Client, remotePath string, data []byte, mode string) error {
	session, err := client.NewSession()
	if err != nil {
		return fmt.Errorf("创建 SSH 会话失败: %w", err)
	}
	defer session.Close()

	// 通过 stdin 写入数据 + 使用硬编码的路径参数
	// 注意：remotePath 需要是硬编码或经过严格校验的路径
	pipeWriter, err := session.StdinPipe()
	if err != nil {
		return fmt.Errorf("获取 stdin 管道失败: %w", err)
	}

	// 收集 stderr
	var stderr bytes.Buffer
	session.Stderr = &stderr

	// 在远程执行 cat 接收 stdin 数据
	// 路径通过验证确保安全，不包含用户可控的 shell 特殊字符
	if err := session.Start(fmt.Sprintf("cat > '%s' && chmod %s '%s'", remotePath, mode, remotePath)); err != nil {
		return fmt.Errorf("启动远程文件写入失败: %w", err)
	}

	// 通过 stdin 管道写入数据
	if _, err := pipeWriter.Write(data); err != nil {
		pipeWriter.Close()
		return fmt.Errorf("写入数据到管道失败: %w", err)
	}
	pipeWriter.Close()

	// 等待命令完成
	if err := session.Wait(); err != nil {
		return fmt.Errorf("远程文件写入失败 %s: %w (stderr: %s)", remotePath, err, stderr.String())
	}
	return nil
}

// runRemoteCmd 在远程执行命令并返回 stdout（仅用于无法通过文件操作实现的场景）
// ⚠️ 尽量使用 writeRemoteFile 代替，避免构造 shell 命令
func (s *SSHService) runCmd(client *ssh.Client, cmd string) (string, error) {
	session, err := client.NewSession()
	if err != nil {
		return "", err
	}
	defer session.Close()

	var stdout, stderr bytes.Buffer
	session.Stdout = &stdout
	session.Stderr = &stderr

	if err := session.Run(cmd); err != nil {
		return stdout.String(), err
	}
	return stdout.String(), nil
}

// ====== 远程操作实现 ======

// GetHostInfo 远程获取主机信息
func (s *SSHService) GetHostInfo(cfg *SSHConfig) (*HostInfo, error) {
	client, err := s.connect(cfg)
	if err != nil {
		return nil, fmt.Errorf("SSH 连接失败: %w", err)
	}
	defer client.Close()

	info := &HostInfo{}

	// 获取主机名
	if out, err := s.runCmd(client, "hostname -f 2>/dev/null || hostname"); err == nil {
		info.Hostname = strings.TrimSpace(out)
	}

	// 获取 OS 信息
	if out, err := s.runCmd(client, "cat /etc/os-release 2>/dev/null | grep -E '^ID=|^VERSION_ID='"); err == nil {
		for _, line := range strings.Split(out, "\n") {
			if strings.HasPrefix(line, "ID=") {
				info.OSType = strings.Trim(strings.TrimPrefix(line, "ID="), "\"")
			}
			if strings.HasPrefix(line, "VERSION_ID=") {
				info.OSVersion = strings.Trim(strings.TrimPrefix(line, "VERSION_ID="), "\"")
			}
		}
	}

	// 获取主机公钥
	keyFiles := []string{
		"/etc/ssh/ssh_host_ed25519_key.pub",
		"/etc/ssh/ssh_host_rsa_key.pub",
		"/etc/ssh/ssh_host_ecdsa_key.pub",
	}
	for _, kf := range keyFiles {
		if out, err := s.runCmd(client, "cat "+kf+" 2>/dev/null"); err == nil && out != "" {
			info.PublicKey = strings.TrimSpace(out)
			break
		}
	}

	// 检查主机证书
	if out, err := s.runCmd(client, "cat /etc/ssh/ssh_host_ed25519_key-cert.pub 2>/dev/null | head -c 50"); err == nil && out != "" {
		info.HasHostCert = true
	}

	// 获取 SSH 版本
	if out, err := s.runCmd(client, "sshd -V 2>&1 | head -1 || ssh -V 2>&1"); err == nil {
		info.SSHVersion = strings.TrimSpace(out)
	}

	return info, nil
}

// DeployCACert 部署 CA 公钥到目标服务器
func (s *SSHService) DeployCACert(cfg *SSHConfig, caPubKeyContent string) error {
	client, err := s.connect(cfg)
	if err != nil {
		return err
	}
	defer client.Close()

	// 创建目录（硬编码路径，安全）
	if _, err := s.runCmd(client, "mkdir -p /etc/ssh/auth_principals /etc/ssh/krl"); err != nil {
		return fmt.Errorf("目录创建失败: %w", err)
	}

	// 通过 stdin 安全写入 CA 公钥
	if err := s.writeRemoteFile(client, "/etc/ssh/ca_user_key.pub", caPubKeyContent, "644"); err != nil {
		return fmt.Errorf("CA 公钥部署失败: %w", err)
	}

	return nil
}

// DeployHostCert 部署主机证书到目标服务器
func (s *SSHService) DeployHostCert(cfg *SSHConfig, certContent string) error {
	client, err := s.connect(cfg)
	if err != nil {
		return err
	}
	defer client.Close()

	// 通过 stdin 安全写入主机证书
	if err := s.writeRemoteFile(client, "/etc/ssh/ssh_host_ed25519_key-cert.pub", certContent, "600"); err != nil {
		return fmt.Errorf("主机证书部署失败: %w", err)
	}

	return nil
}

// ConfigSSHD 配置 sshd 使用 CA 认证
func (s *SSHService) ConfigSSHD(cfg *SSHConfig) error {
	client, err := s.connect(cfg)
	if err != nil {
		return err
	}
	defer client.Close()

	// 备份原配置
	backupCmd := "cp /etc/ssh/sshd_config /etc/ssh/sshd_config.bak.$(date +%Y%m%d) 2>/dev/null; echo ok"
	if _, err := s.runCmd(client, backupCmd); err != nil {
		return fmt.Errorf("备份失败: %w", err)
	}

	// 添加 CA 配置项
	configLines := []string{
		"",
		"# SSH CA 认证配置（由管理系统添加）",
		"HostCertificate /etc/ssh/ssh_host_ed25519_key-cert.pub",
		"TrustedUserCAKeys /etc/ssh/ca_user_key.pub",
		"AuthorizedPrincipalsFile /etc/ssh/auth_principals/%u",
		"LogLevel VERBOSE",
	}

	// 逐行检查并添加
	for _, line := range configLines {
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key := strings.Split(line, " ")[0]
		checkCmd := fmt.Sprintf("grep -q '^%s' /etc/ssh/sshd_config || echo '%s' >> /etc/ssh/sshd_config", key, line)
		s.runCmd(client, checkCmd)
	}

	// 测试配置
	if _, err := s.runCmd(client, "sshd -t"); err != nil {
		return fmt.Errorf("SSHD 配置验证失败: %w", err)
	}

	// 重载 sshd
	if _, err := s.runCmd(client, "systemctl reload sshd 2>/dev/null || service sshd reload 2>/dev/null || echo '需手动重载'"); err != nil {
		return fmt.Errorf("SSHD 重载失败: %w", err)
	}

	return nil
}

// DeployPrincipal 部署用户 principal 配置（使用 StdinPipe 替代 shell heredoc，防止命令注入）
func (s *SSHService) DeployPrincipal(cfg *SSHConfig, username, principals string) error {
	// 严格校验用户名（用于文件名）
	if err := validateSSHUsername(username); err != nil {
		return err
	}

	client, err := s.connect(cfg)
	if err != nil {
		return err
	}
	defer client.Close()

	// 确保目录存在
	if _, err := s.runCmd(client, "mkdir -p /etc/ssh/auth_principals"); err != nil {
		return fmt.Errorf("创建目录失败: %w", err)
	}

	// 通过 stdin 安全写入 principal 文件（principals 内容通过管道传输，不进入 shell 命令）
	remotePath := fmt.Sprintf("/etc/ssh/auth_principals/%s", username)
	if err := s.writeRemoteFile(client, remotePath, principals+"\n", "644"); err != nil {
		return fmt.Errorf("principal 配置失败: %w", err)
	}
	return nil
}

// SyncKRL 同步 KRL（密钥撤销列表）到目标服务器
func (s *SSHService) SyncKRL(cfg *SSHConfig, krlContent []byte) error {
	client, err := s.connect(cfg)
	if err != nil {
		return err
	}
	defer client.Close()

	// 创建 KRL 目录
	if _, err := s.runCmd(client, "mkdir -p /etc/ssh/krl"); err != nil {
		return fmt.Errorf("创建 KRL 目录失败: %w", err)
	}

	// 通过 stdin 安全写入 KRL 文件（二进制，使用 writeRemoteFileBytes）
	if err := s.writeRemoteFileBytes(client, "/etc/ssh/krl/revoked_keys", krlContent, "644"); err != nil {
		return fmt.Errorf("KRL 同步失败: %w", err)
	}

	return nil
}

// DisablePasswordAuth 关闭远程主机的密码认证
func (s *SSHService) DisablePasswordAuth(cfg *SSHConfig) error {
	client, err := s.connect(cfg)
	if err != nil {
		return err
	}
	defer client.Close()

	// 检查当前状态，如果已经是 no 则跳过
	if out, _ := s.runCmd(client, `sshd -T 2>/dev/null | grep '^passwordauthentication' | awk '{print $2}'`); strings.TrimSpace(out) == "no" {
		return nil
	}

	// 备份原配置
	s.runCmd(client, "cp /etc/ssh/sshd_config /etc/ssh/sshd_config.bak.$(date +%Y%m%d) 2>/dev/null")

	// 替换 PasswordAuthentication yes 为 no，如果没有则追加
	cmds := []string{
		`sed -i 's/^PasswordAuthentication yes/PasswordAuthentication no/' /etc/ssh/sshd_config`,
		`grep -q '^PasswordAuthentication' /etc/ssh/sshd_config || echo 'PasswordAuthentication no' >> /etc/ssh/sshd_config`,
	}
	for _, cmd := range cmds {
		if _, err := s.runCmd(client, cmd); err != nil {
			return fmt.Errorf("修改配置失败: %w", err)
		}
	}

	// 验证配置
	if _, err := s.runCmd(client, "sshd -t"); err != nil {
		return fmt.Errorf("SSHD 配置验证失败: %w", err)
	}

	// 重载 sshd
	if _, err := s.runCmd(client, "systemctl reload sshd 2>/dev/null || service sshd reload 2>/dev/null || echo '需手动重载'"); err != nil {
		return fmt.Errorf("SSHD 重载失败: %w", err)
	}

	return nil
}

// DeployClientConfig 部署客户端信任配置（@cert-authority 条目到指定用户的 ~/.ssh/known_hosts）
func (s *SSHService) DeployClientConfig(cfg *SSHConfig, domainPattern, caPubKeyContent, username string) error {
	if err := validateDomainPattern(domainPattern); err != nil {
		return err
	}
	if err := validateSSHUsername(username); err != nil {
		return fmt.Errorf("无效的用户名: %w", err)
	}

	client, err := s.connect(cfg)
	if err != nil {
		return err
	}
	defer client.Close()

	certAuthLine := fmt.Sprintf("@cert-authority %s %s", domainPattern, caPubKeyContent)

	cmds := []string{
		fmt.Sprintf("id %s 2>/dev/null || useradd -m %s", username, username),
		fmt.Sprintf("mkdir -p ~%s/.ssh && chmod 700 ~%s/.ssh", username, username),
		fmt.Sprintf("touch ~%s/.ssh/known_hosts", username),
		fmt.Sprintf("grep -vF '@cert-authority %s' ~%s/.ssh/known_hosts 2>/dev/null > ~%s/.ssh/known_hosts.tmp || true", domainPattern, username, username),
		fmt.Sprintf("echo '%s' >> ~%s/.ssh/known_hosts.tmp", certAuthLine, username),
		fmt.Sprintf("mv ~%s/.ssh/known_hosts.tmp ~%s/.ssh/known_hosts", username, username),
		fmt.Sprintf("chmod 600 ~%s/.ssh/known_hosts", username),
		fmt.Sprintf("chown -R %s:%s ~%s/.ssh", username, username, username),
	}

	var lastErr error
	for _, cmd := range cmds {
		if _, err := s.runCmd(client, cmd); err != nil {
			lastErr = err
		}
	}

	if lastErr != nil {
		return fmt.Errorf("写入 known_hosts 失败: %w", lastErr)
	}

	return nil
}

// DeployUserCert 部署用户证书到远程主机的 ~/.ssh 目录
func (s *SSHService) DeployUserCert(cfg *SSHConfig, username, certContent, keyFilename string) error {
	if err := validateSSHUsername(username); err != nil {
		return fmt.Errorf("无效的用户名: %w", err)
	}
	if certContent == "" {
		return fmt.Errorf("证书内容不能为空")
	}
	if keyFilename == "" {
		keyFilename = "id_ed25519"
	}
	if strings.Contains(keyFilename, "..") || strings.ContainsAny(keyFilename, "/") {
		return fmt.Errorf("非法的密钥文件名: %s", keyFilename)
	}

	client, err := s.connect(cfg)
	if err != nil {
		return err
	}
	defer client.Close()

	cmds := []string{
		fmt.Sprintf("id %s 2>/dev/null || useradd -m %s", username, username),
		fmt.Sprintf("mkdir -p ~%s/.ssh && chmod 700 ~%s/.ssh", username, username),
	}
	for _, cmd := range cmds {
		if _, err := s.runCmd(client, cmd); err != nil {
			return fmt.Errorf("初始化用户 .ssh 目录失败: %w", err)
		}
	}

	certFilename := keyFilename + "-cert.pub"
	out, err := s.runCmd(client, fmt.Sprintf("eval echo ~%s/.ssh/%s", username, certFilename))
	if err != nil {
		return fmt.Errorf("获取家目录路径失败: %w", err)
	}
	remotePath := strings.TrimSpace(out)

	if err := s.writeRemoteFile(client, remotePath, certContent, "600"); err != nil {
		return fmt.Errorf("用户证书部署失败: %w", err)
	}

	sshDirPath := strings.TrimSuffix(remotePath, "/"+certFilename)
	if _, err := s.runCmd(client, fmt.Sprintf("chown -R %s:%s %s", username, username, sshDirPath)); err != nil {
		return fmt.Errorf("设置证书文件所有权失败: %w", err)
	}

	return nil
}

// CheckStatus 检查服务器 CA 配置状态
type ServerStatus struct {
	HasCAKey            bool   `json:"has_ca_key"`
	HasHostCert         bool   `json:"has_host_cert"`
	SSHDConfigured      bool   `json:"sshd_configured"`
	HasKRL              bool   `json:"has_krl"`
	PasswordAuthEnabled bool   `json:"password_auth_enabled"`
	Online              bool   `json:"online"`
	Error               string `json:"error,omitempty"`
}

func (s *SSHService) CheckStatus(cfg *SSHConfig) *ServerStatus {
	status := &ServerStatus{Online: true}

	client, err := s.connect(cfg)
	if err != nil {
		status.Online = false
		status.Error = fmt.Sprintf("连接失败: %v", err)
		return status
	}
	defer client.Close()

	// 检查 CA 公钥
	if out, _ := s.runCmd(client, "test -f /etc/ssh/ca_user_key.pub && echo yes"); out == "yes\n" {
		status.HasCAKey = true
	}

	// 检查主机证书
	if out, _ := s.runCmd(client, "test -f /etc/ssh/ssh_host_ed25519_key-cert.pub && echo yes"); out == "yes\n" {
		status.HasHostCert = true
	}

	// 检查 sshd 配置
	if out, _ := s.runCmd(client, "grep -q 'TrustedUserCAKeys' /etc/ssh/sshd_config && echo yes"); out == "yes\n" {
		status.SSHDConfigured = true
	}

	// 检查 KRL
	if out, _ := s.runCmd(client, "test -f /etc/ssh/krl/revoked_keys && echo yes"); out == "yes\n" {
		status.HasKRL = true
	}

	// 检查密码认证状态
	if out, _ := s.runCmd(client, `sshd -T 2>/dev/null | grep '^passwordauthentication' | awk '{print $2}'`); strings.TrimSpace(out) == "no" {
		status.PasswordAuthEnabled = false
	} else {
		status.PasswordAuthEnabled = true
	}

	return status
}

// ====== 主机密钥验证 ======

// hostKeyCallback TOFU（Trust On First Use）主机密钥验证回调
// 首次连接时信任并记录主机密钥，后续连接验证密钥一致性
func (s *SSHService) hostKeyCallback() ssh.HostKeyCallback {
	// 检查 known_hosts 文件路径是否已配置
	if s.KnownHostsPath == "" {
		// 未配置路径时使用宽松模式
		fmt.Printf("[SSH] ⚠️ 警告: KnownHostsPath 未配置，跳过主机密钥验证\n")
		return ssh.InsecureIgnoreHostKey()
	}

	// 确保目录存在（如果失败，记录错误但仍尝试继续）
	if err := os.MkdirAll(filepath.Dir(s.KnownHostsPath), 0700); err != nil {
		fmt.Printf("[SSH] ⚠️ 警告: 创建 known_hosts 目录失败: %v，跳过主机密钥验证\n", err)
		return ssh.InsecureIgnoreHostKey()
	}

	// 尝试创建 known_hosts 文件
	f, err := os.OpenFile(s.KnownHostsPath, os.O_APPEND|os.O_CREATE|os.O_RDONLY, 0644)
	if err != nil {
		fmt.Printf("[SSH] ⚠️ 警告: 打开 known_hosts 文件失败: %v，跳过主机密钥验证\n", err)
		return ssh.InsecureIgnoreHostKey()
	}
	f.Close()

	// 创建 knownhosts 回调
	callback, err := knownhosts.New(s.KnownHostsPath)
	if err != nil {
		fmt.Printf("[SSH] ⚠️ 警告: 加载 known_hosts 失败: %v，跳过主机密钥验证\n", err)
		return ssh.InsecureIgnoreHostKey()
	}

	return func(hostname string, remote net.Addr, key ssh.PublicKey) error {
		err := callback(hostname, remote, key)
		if err == nil {
			return nil // 主机已知且密钥匹配
		}

		var keyErr *knownhosts.KeyError
		if errors.As(err, &keyErr) && len(keyErr.Want) == 0 {
			// 未知主机（原始密钥）：信任首次使用（TOFU），记录主机密钥
			return s.addKnownHost(hostname, key)
		}

		// 主机出示证书但 CA 未受信任：自动信任 CA 并重试验证
		if cert, ok := key.(*ssh.Certificate); ok {
			if addErr := s.addCertAuthority(hostname, cert); addErr == nil {
				newCallback, newErr := knownhosts.New(s.KnownHostsPath)
				if newErr == nil {
					if retryErr := newCallback(hostname, remote, key); retryErr == nil {
						fmt.Printf("[SSH] 已自动信任 CA 证书用于主机 %s\n", hostname)
						return nil
					}
				}
			}
		}

		// 主机密钥变更！可能存在中间人攻击
		return fmt.Errorf("⚠️ 安全警告：主机 %s 的密钥已变更！\n"+
			"  可能原因：中间人攻击 或 主机密钥被重新生成\n"+
			"  如需接受新密钥，请删除文件: %s 后重试\n"+
			"  原始错误: %w", hostname, s.KnownHostsPath, err)
	}
}

// addCertAuthority 将 CA 公钥以 @cert-authority 条目添加到 known_hosts 文件
// 从主机出示的证书中提取签名 CA 公钥，用于验证该主机后续的证书
func (s *SSHService) addCertAuthority(hostname string, cert *ssh.Certificate) error {
	if s.KnownHostsPath == "" {
		return nil
	}

	caKey := cert.SignatureKey
	caKeyBytes := ssh.MarshalAuthorizedKey(caKey)
	line := fmt.Sprintf("@cert-authority %s %s", hostname, strings.TrimSpace(string(caKeyBytes)))

	f, err := os.OpenFile(s.KnownHostsPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	defer f.Close()

	_, err = f.WriteString(line + "\n")
	if err == nil {
		fmt.Printf("[SSH] 已将 CA 公钥加入 known_hosts（@cert-authority %s）\n", hostname)
	}
	return err
}

// addKnownHost 将主机密钥添加到 known_hosts 文件
func (s *SSHService) addKnownHost(hostname string, key ssh.PublicKey) error {
	if s.KnownHostsPath == "" {
		return nil
	}

	line := knownhosts.Line([]string{hostname}, key)
	f, err := os.OpenFile(s.KnownHostsPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	defer f.Close()

	_, err = f.WriteString(line + "\n")
	if err == nil {
		fmt.Printf("[SSH] 已将主机 %s 密钥加入 known_hosts\n", hostname)
	}
	return err
}

// ====== SSH 连接 ======

// connect 建立 SSH 连接（尝试所有可用的认证方式）
func (s *SSHService) connect(cfg *SSHConfig) (*ssh.Client, error) {
	if cfg.User == "" {
		return nil, fmt.Errorf("SSH 用户名为空，请在主机配置中设置 SSH 用户")
	}

	addr := fmt.Sprintf("%s:%d", cfg.Host, cfg.Port)
	var authMethods []ssh.AuthMethod

	// 1. 收集所有可用的 SSH 密钥
	var signers []ssh.Signer
	keyPaths := []string{}

	if cfg.KeyPath != "" {
		keyPaths = append(keyPaths, cfg.KeyPath)
	}

	homeDir, _ := os.UserHomeDir()
	if homeDir != "" {
		keyPaths = append(keyPaths,
			filepath.Join(homeDir, ".ssh", "id_ed25519"),
			filepath.Join(homeDir, ".ssh", "id_rsa"),
			filepath.Join(homeDir, ".ssh", "id_ecdsa"),
		)
	}

	for _, kp := range keyPaths {
		if kp == "" {
			continue
		}
		key, err := os.ReadFile(kp)
		if err != nil {
			continue
		}
		signer, err := ssh.ParsePrivateKey(key)
		if err != nil {
			continue
		}
		signers = append(signers, signer)
	}

	if len(signers) > 0 {
		authMethods = append(authMethods, ssh.PublicKeys(signers...))
	}

	if cfg.Password != "" {
		authMethods = append(authMethods, ssh.Password(cfg.Password))
	}

	if len(authMethods) == 0 {
		return nil, fmt.Errorf("无可用认证方式（未找到 SSH 密钥，也未配置密码）")
	}

	config := &ssh.ClientConfig{
		User:            cfg.User,
		Auth:            authMethods,
		HostKeyCallback: s.hostKeyCallback(),
		Timeout:         s.Timeout,
	}

	return ssh.Dial("tcp", addr, config)
}

// Ensure io.Writer interface compatibility
