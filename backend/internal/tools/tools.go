package tools

import (
	"crypto/md5"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/zeromicro/go-zero/core/logx"
	"golang.org/x/crypto/bcrypt"
)

func HashPassword(password string) (string, error) {
	hashedBytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hashedBytes), nil
}

func CheckPasswordHash(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

func md5Hex(v string) string {
	if v == "" {
		return ""
	}
	sum := md5.Sum([]byte(v))
	return hex.EncodeToString(sum[:])
}

func isMD5Hex(v string) bool {
	if len(v) != 32 {
		return false
	}
	_, err := hex.DecodeString(v)
	return err == nil
}

func isBcryptHash(v string) bool {
	return strings.HasPrefix(v, "$2a$") || strings.HasPrefix(v, "$2b$") || strings.HasPrefix(v, "$2y$")
}

func StrFromAny(v any) string {
	if v == nil {
		return ""
	}
	switch x := v.(type) {
	case string:
		return strings.TrimSpace(x)
	default:
		return strings.TrimSpace(fmt.Sprintf("%v", x))
	}
}

func ParseBrowserPlatform(ua string) (string, string) {
	ua = strings.TrimSpace(ua)
	if ua == "" {
		return "Unknown", "Unknown"
	}
	l := strings.ToLower(ua)
	platform := "Unknown"
	switch {
	case strings.Contains(l, "windows"):
		platform = "Windows"
	case strings.Contains(l, "mac os x") || strings.Contains(l, "macintosh"):
		platform = "MacOS"
	case strings.Contains(l, "android"):
		platform = "Android"
	case strings.Contains(l, "iphone") || strings.Contains(l, "ipad") || strings.Contains(l, "ios"):
		platform = "iOS"
	case strings.Contains(l, "linux"):
		platform = "Linux"
	}
	browser := "Unknown"
	switch {
	case strings.Contains(l, "edg/"):
		browser = "Edge"
	case strings.Contains(l, "chrome/") && !strings.Contains(l, "edg/"):
		browser = "Chrome"
	case strings.Contains(l, "firefox/"):
		browser = "Firefox"
	case strings.Contains(l, "safari/") && !strings.Contains(l, "chrome/"):
		browser = "Safari"
	}
	return browser, platform
}

func UniqueId() string {
	// return hex.EncodeToString(uuid)
	id := uuid.New()
	return id.String()
}

func IsImage(file io.Reader) (bool, error) {
	// 读取文件前 512 字节（用于检测 MIME 类型）
	buffer := make([]byte, 512)
	_, err := file.Read(buffer)
	if err != nil && err != io.EOF {
		return false, err
	}

	// 检测 MIME 类型
	mimeType := http.DetectContentType(buffer)

	// 重置文件指针（关键步骤！）
	if seeker, ok := file.(io.Seeker); ok {
		seeker.Seek(0, 0) // 将指针重置到文件开头
	}

	// 判断是否为图片类型（例如 image/jpeg, image/png 等）
	if !strings.HasPrefix(mimeType, "image/") {
		return false, nil
	}

	exts, _ := mime.ExtensionsByType(mimeType) // 根据 MIME 类型获取合法后缀
	if len(exts) == 0 {
		return false, errors.New("Invalid file type")
	}

	return strings.HasPrefix(mimeType, "image/"), nil
}

func UploadAccessUserPicToLocal(r *http.Request) (fileUrl string, err error) {
	err = r.ParseMultipartForm(10 << 20) // 设置最大上传大小为 10MB
	if err != nil {
		logx.Info(err)
		return "", errors.New("Error parsing form data")
	}
	// 获取文件
	file, _, err := r.FormFile("img")
	if err != nil {
		if err == http.ErrMissingFile {
			logx.Info("No file was uploaded.")
			return "", nil
		}
		logx.Info("Error Retrieving the File,", err)
		return "", errors.New("Error Retrieving the File")
	}
	defer file.Close()
	isImg, err := IsImage(file)
	if err != nil || !isImg {
		logx.Info("invalid the File type,", err)
		return "", errors.New("Pls upload image file")
	}
	// 创建目标文件
	date := time.Now().Format("20060102")
	dir := fmt.Sprintf("./images/%s", date)
	err = os.MkdirAll(dir, 0755)
	if err != nil {
		logx.Info(err)
		return "", errors.New("make access_user dir error")
	}

	fileUrl = fmt.Sprintf("%s/%s.jpeg", dir, UniqueId())
	logx.Info("file url:", fileUrl)
	// f, err := os.OpenFile(fileUrl, os.O_WRONLY|os.O_CREATE, 0755)
	f, err := os.Create(fileUrl)
	if err != nil {
		logx.Info(err)
		return "", errors.New("Error saving uploaded file")
	}
	defer f.Close()
	// 将上传的文件内容复制到目标文件中
	_, err = io.Copy(f, file)
	if err != nil {
		logx.Info(err)
		return "", errors.New("Error writing to uploaded file")
	}
	return strings.TrimLeft(fileUrl, "."), nil
}
