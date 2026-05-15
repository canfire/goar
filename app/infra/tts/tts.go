// Package tts 封装 edge-tts CLI 调用, 生成英语语音 MP3.
//
// 依赖: 本地安装 edge-tts (pip install edge-tts).
// 完全免费, 使用微软 Edge 在线 TTS 服务, 无需 API key.
//
// 默认使用英式女声 en-GB-SoniaNeural, 可通过 WithVoice 切换.
package tts

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

// 默认语音.
const (
	VoiceEnGBSonia = "en-GB-SoniaNeural" // 英式女声
	VoiceEnGBRyan  = "en-GB-RyanNeural"  // 英式男声
	VoiceEnUSGuy   = "en-US-GuyNeural"   // 美式男声
	VoiceEnUSJenny = "en-US-JennyNeural" // 美式女声
)

// Client edge-tts CLI 封装.
type Client struct {
	voice   string
	binPath string // edge-tts 可执行文件路径, 空则从 PATH 查找
}

// Option 构造选项.
type Option func(*Client)

// WithVoice 设置语音.
func WithVoice(voice string) Option {
	return func(c *Client) { c.voice = voice }
}

// WithBinPath 指定 edge-tts 可执行文件路径.
func WithBinPath(p string) Option {
	return func(c *Client) { c.binPath = p }
}

// New 构造 TTS 客户端.
func New(opts ...Option) *Client {
	c := &Client{voice: VoiceEnGBSonia}
	for _, opt := range opts {
		opt(c)
	}
	return c
}

// Synthesize 将文本合成为 MP3 音频, 返回 MP3 字节.
//
// 内部流程: 调用 edge-tts CLI 写入临时文件, 读取后删除.
func (c *Client) Synthesize(ctx context.Context, text string) ([]byte, error) {
	if text == "" {
		return nil, errors.New("text is empty")
	}
	bin := c.binPath
	if bin == "" {
		var err error
		bin, err = exec.LookPath("edge-tts")
		if err != nil {
			return nil, fmt.Errorf("edge-tts not found in PATH, install with: pip install edge-tts")
		}
	}

	// 创建临时文件
	tmpDir := os.TempDir()
	outFile := filepath.Join(tmpDir, fmt.Sprintf("tts_%d.mp3", os.Getpid()))
	defer os.Remove(outFile)

	args := []string{
		"--voice", c.voice,
		"--text", text,
		"--write-media", outFile,
	}
	cmd := exec.CommandContext(ctx, bin, args...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("edge-tts failed: %w, stderr: %s", err, stderr.String())
	}

	data, err := os.ReadFile(outFile)
	if err != nil {
		return nil, fmt.Errorf("read output: %w", err)
	}
	if len(data) == 0 {
		return nil, errors.New("edge-tts produced empty output")
	}
	return data, nil
}

// Available 检查 edge-tts CLI 是否可用.
func (c *Client) Available() bool {
	bin := c.binPath
	if bin == "" {
		var err error
		bin, err = exec.LookPath("edge-tts")
		return err == nil
	}
	_, err := os.Stat(bin)
	return err == nil
}
