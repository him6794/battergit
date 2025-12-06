package logger

import (
	"fmt"
	"os"
	"path/filepath"
	"time"
)

var logFile *os.File
var logPath string

// Init 初始化日誌系統
func Init() error {
	// 取得執行檔所在目錄
	exePath, err := os.Executable()
	if err != nil {
		exePath = "."
	}
	exeDir := filepath.Dir(exePath)
	
	// 日誌檔案路徑
	logPath = filepath.Join(exeDir, "battergit.log")
	
	// 開啟或建立日誌檔案（追加模式）
	logFile, err = os.OpenFile(logPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	
	// 寫入啟動訊息
	Info("BatterGit 啟動")
	return nil
}

// Close 關閉日誌檔案
func Close() {
	if logFile != nil {
		logFile.Close()
	}
}

// GetLogPath 取得日誌檔案路徑
func GetLogPath() string {
	return logPath
}

// write 寫入日誌
func write(level, msg string) {
	if logFile == nil {
		return
	}
	timestamp := time.Now().Format("2006-01-02 15:04:05")
	line := fmt.Sprintf("[%s] [%s] %s\n", timestamp, level, msg)
	logFile.WriteString(line)
}

// Info 記錄一般訊息
func Info(msg string) {
	write("INFO", msg)
}

// Error 記錄錯誤
func Error(msg string) {
	write("ERROR", msg)
}

// Errorf 記錄格式化錯誤
func Errorf(format string, args ...interface{}) {
	write("ERROR", fmt.Sprintf(format, args...))
}

// Infof 記錄格式化訊息
func Infof(format string, args ...interface{}) {
	write("INFO", fmt.Sprintf(format, args...))
}

// Command 記錄執行的命令
func Command(cmd string, output string, err error) {
	if err != nil {
		write("CMD_ERROR", fmt.Sprintf("命令: %s\n輸出: %s\n錯誤: %v", cmd, output, err))
	} else {
		write("CMD", fmt.Sprintf("命令: %s", cmd))
	}
}
