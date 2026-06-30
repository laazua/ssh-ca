package services

import (
	"bytes"
	"crypto/rand"
	"fmt"
	"math/big"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

// CAService 处理 CA 相关操作
type CAService struct {
	BaseDir    string
	CertsDir   string
	CASshDir   string
	KRLPath    string
}

// NewCAService 创建 CA 服务实例
func NewCAService(baseDir, certsDir, krlPath string) *CAService {
	return &CAService{
		BaseDir:  baseDir,
		CertsDir: certsDir,
		CASshDir: filepath.Join(baseDir, "intermediate_ca"),
		KRLPath:  krlPath,
	}
}

// CAInfo 返回 CA 信息
type CAInfo struct {
	CAExists     bool   `json:"ca_exists"`
	CAPubKeyFP   string `json:"ca_pub_key_fp"`
	CAAlgorithm  string `json:"ca_algorithm"`
	CACertFile   string `json:"ca_cert_file"`
	CACertInfo   string `json:"ca_cert_info"`
	CertIssued   int64  `json:"cert_issued"`
	CertActive   int64  `json:"cert_active"`
	CertRevoked  int64  `json:"cert_revoked"`
}

// GetCAInfo 获取 CA 当前状态
func (s *CAService) GetCAInfo() *CAInfo {
	info := &CAInfo{}

	caCertPath := filepath.Join(s.CASshDir, "intermediate_ca_key-cert.pub")
	caPubKeyPath := filepath.Join(s.CASshDir, "intermediate_ca_key.pub")

	// 检查 CA 是否存在
	if _, err := os.Stat(caPubKeyPath); err == nil {
		info.CAExists = true
		info.CAAlgorithm = "ED25519"

		// 获取 CA 公钥指纹
		if fp, err := s.getKeyFingerprint(caPubKeyPath); err == nil {
			info.CAPubKeyFP = fp
		}
	}

	// 检查 CA 证书
	if _, err := os.Stat(caCertPath); err == nil {
		info.CACertFile = caCertPath
		if output, err := s.runCmd("ssh-keygen", "-L", "-f", caCertPath); err == nil {
			info.CACertInfo = output
		}
	}

	return info
}

// SignCertResult 证书签发结果
type SignCertResult struct {
	Content    string `json:"content"`
	Serial     int64  `json:"serial"`
	KeyID      string `json:"key_id"`
	CAPubKeyFP string `json:"ca_pub_key_fp"`
}

// SignHostCert 签发主机证书
func (s *CAService) SignHostCert(hostname, pubKeyContent, principals string, validityDays int) (*SignCertResult, error) {
	return s.signCert(hostname, pubKeyContent, principals, validityDays, true)
}

// SignUserCert 签发用户证书
// principals: 证书主体名称列表（逗号分隔）
// sourceIP: 源 IP 限制（可选，如 "10.0.0.0/8"）
func (s *CAService) SignUserCert(username, pubKeyContent, principals string, validityDays int, sourceIP string) (*SignCertResult, error) {
	// 将源 IP 限制附加到 principals（ssh-keygen 使用 source-address= 语法）
	if sourceIP != "" {
		principals = fmt.Sprintf("%s,source-address=%s", principals, sourceIP)
	}
	return s.signCert(username, pubKeyContent, principals, validityDays, false)
}

// signCert 通用证书签发
func (s *CAService) signCert(identity, pubKeyContent, principals string, validityDays int, isHost bool) (*SignCertResult, error) {
	if err := validatePrincipals(principals); err != nil {
		return nil, err
	}
	// 1. 准备临时公钥文件
		_ = "user"  // certType
	certDir := "users"
	prefix := "user"
	if isHost {
		_ = "host"  // certType
		certDir = "hosts"
		prefix = "host"
	}

	pubKeyFile := filepath.Join(s.CertsDir, certDir, identity+".pub")
	if err := os.WriteFile(pubKeyFile, []byte(strings.TrimSpace(pubKeyContent)+"\n"), 0644); err != nil {
		return nil, fmt.Errorf("写入公钥文件失败: %w", err)
	}

	// 2. 准备 CA 私钥路径
	caKey := filepath.Join(s.CASshDir, "intermediate_ca_key")

		// 3. 构建 ssh-keygen 命令
		keyID := fmt.Sprintf("%s-%s-%s", prefix, identity, time.Now().Format("20060102"))
		// 序列号：时间戳 + 随机数（防止毫秒级并发碰撞）
		now := time.Now().UnixMilli()
		randSuffix, _ := rand.Int(rand.Reader, big.NewInt(9999))
		serial := now*10000 + randSuffix.Int64()
		validity := fmt.Sprintf("+0d:+%dd", validityDays)

	args := []string{
		"-s", caKey,
		"-I", keyID,
		"-n", principals,
		"-V", validity,
		"-z", strconv.FormatInt(serial, 10),
	}

	if isHost {
		args = append(args, "-h")
	}

	// 添加常用扩展
	args = append(args, "-O", "permit-pty", "-O", "permit-port-forwarding")
	args = append(args, pubKeyFile)

	// 4. 执行签名
	output, err := s.runCmd("ssh-keygen", args...)
	if err != nil {
		return nil, fmt.Errorf("证书签发失败: %w\n输出: %s", err, output)
	}

	// 5. 读取生成的证书
	// 注意：ssh-keygen -s 会将输入文件 .pub 后缀替换为 -cert.pub
	// 例如 id.pub → id-cert.pub，而不是 id.pub-cert.pub
	certFile := strings.TrimSuffix(pubKeyFile, ".pub") + "-cert.pub"
	certContent, err := os.ReadFile(certFile)
	if err != nil {
		return nil, fmt.Errorf("读取证书文件失败: %w", err)
	}

	// 6. 获取证书信息
	certInfo, _ := s.runCmd("ssh-keygen", "-L", "-f", certFile)

	_ = certInfo // 可用于日志

	// 获取 CA 公钥指纹
	caPubKeyFP, _ := s.GetCAFingerprint()

	return &SignCertResult{
		Content:    string(certContent),
		Serial:     serial,
		KeyID:      keyID,
		CAPubKeyFP: caPubKeyFP,
	}, nil
}

// RevokeCert 撤销证书
func (s *CAService) RevokeCert(serial int64) error {
	krlDir := filepath.Dir(s.KRLPath)
	if err := os.MkdirAll(krlDir, 0755); err != nil {
		return err
	}

	// 如果 KRL 不存在，先创建
	if _, err := os.Stat(s.KRLPath); os.IsNotExist(err) {
		caKey := filepath.Join(s.CASshDir, "intermediate_ca_key")
		if _, err := s.runCmd("ssh-keygen", "-k", "-f", s.KRLPath, "-s", caKey); err != nil {
			return fmt.Errorf("创建 KRL 失败: %w", err)
		}
	}

	caKey := filepath.Join(s.CASshDir, "intermediate_ca_key")
	_, err := s.runCmd("ssh-keygen", "-k", "-f", s.KRLPath, "-u", "-s", caKey, "-z", strconv.FormatInt(serial, 10))
	if err != nil {
		return fmt.Errorf("撤销证书失败: %w", err)
	}
	return nil
}

// GetKRLInfo 获取 KRL 信息
func (s *CAService) GetKRLInfo() (string, error) {
	if _, err := os.Stat(s.KRLPath); os.IsNotExist(err) {
		return "KRL 文件不存在（尚未撤销任何证书）", nil
	}
	output, err := s.runCmd("ssh-keygen", "-k", "-f", s.KRLPath, "-Q")
	if err != nil {
		return "", err
	}
	return output, nil
}

// GetCertContent 根据序列号获取证书内容
func (s *CAService) GetCertContent(serial int64) (string, error) {
	// 在所有证书目录中查找
	searchDirs := []string{
		filepath.Join(s.CertsDir, "hosts"),
		filepath.Join(s.CertsDir, "users"),
	}

	for _, dir := range searchDirs {
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, entry := range entries {
			if !strings.HasSuffix(entry.Name(), "-cert.pub") {
				continue
			}
			path := filepath.Join(dir, entry.Name())
			info, err := s.runCmd("ssh-keygen", "-L", "-f", path)
			if err != nil {
				continue
			}
			if strings.Contains(info, fmt.Sprintf("Serial: %d", serial)) {
				content, _ := os.ReadFile(path)
				return string(content), nil
			}
		}
	}
	return "", fmt.Errorf("未找到序列号 %d 的证书", serial)
}

// GetCAFingerprint 获取 CA 公钥指纹
func (s *CAService) GetCAFingerprint() (string, error) {
	caPubKeyPath := filepath.Join(s.CASshDir, "intermediate_ca_key.pub")
	return s.getKeyFingerprint(caPubKeyPath)
}

// GetCAPublicKeyContent 获取 CA 公钥文件内容（用于部署到客户端 known_hosts）
func (s *CAService) GetCAPublicKeyContent() (string, error) {
	caPubKeyPath := filepath.Join(s.CASshDir, "intermediate_ca_key.pub")
	data, err := os.ReadFile(caPubKeyPath)
	if err != nil {
		return "", fmt.Errorf("读取 CA 公钥文件失败: %w", err)
	}
	return strings.TrimSpace(string(data)), nil
}

// caInitMu 防止并发初始化 CA


// validatePrincipals 校验证书 principal 参数
func validatePrincipals(principals string) error {
	if principals == "" {
		return fmt.Errorf("principal 不能为空")
	}
	// 检查是否包含非法字符
	for _, ch := range principals {
		if ch < 32 || ch > 126 {
			return fmt.Errorf("principal 包含非法字符: %q", ch)
		}
	}
	// 检查每个 principal 项（逗号分隔）
	for _, p := range strings.Split(principals, ",") {
		p = strings.TrimSpace(p)
		if p == "" {
			return fmt.Errorf("principal 存在空项")
		}
		// 如果是 source-address= 开头，校验 CIDR
		if strings.HasPrefix(p, "source-address=") {
			cidr := strings.TrimPrefix(p, "source-address=")
			if _, _, err := net.ParseCIDR(cidr); err != nil {
				return fmt.Errorf("无效的 source-address CIDR: %s", cidr)
			}
		}
	}
	return nil
}

var caInitMu sync.Mutex

// InitCA 初始化 CA（生成密钥对）
func (s *CAService) InitCA() error {
	caInitMu.Lock()
	defer caInitMu.Unlock()
	if err := os.MkdirAll(s.CASshDir, 0700); err != nil {
		return err
	}

	caKeyPath := filepath.Join(s.CASshDir, "intermediate_ca_key")
	if _, err := os.Stat(caKeyPath); err == nil {
		return fmt.Errorf("CA 私钥已存在: %s", caKeyPath)
	}

	_, err := s.runCmd("ssh-keygen", "-t", "ed25519", "-f", caKeyPath, "-N", "", "-C", "SSH CA Intermediate Key")
	if err != nil {
		return fmt.Errorf("CA 密钥生成失败: %w", err)
	}

	// 自签名证书（可选的，用于展示）
	certPath := caKeyPath + "-cert.pub"
	_, err = s.runCmd("ssh-keygen", "-s", caKeyPath, "-I", "intermediate-ca", "-h", "-n", "intermediate-ca", "-V", "+0d:+1825d", caKeyPath+".pub")
	if err != nil {
		return fmt.Errorf("CA 自签名失败: %w", err)
	}

	_ = certPath
	return nil
}

// 辅助方法

func (s *CAService) getKeyFingerprint(keyPath string) (string, error) {
	output, err := s.runCmd("ssh-keygen", "-lf", keyPath)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(output), nil
}

func (s *CAService) runCmd(name string, args ...string) (string, error) {
	var stdout, stderr bytes.Buffer
	cmd := exec.Command(name, args...)
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return stderr.String(), fmt.Errorf("命令执行失败: %w (stderr: %s)", err, stderr.String())
	}
	return stdout.String(), nil
}
