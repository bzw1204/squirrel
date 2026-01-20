package logger

import (
	"bytes"
	"context"
	"io"
	"os"
	"testing"
)

// testSwapOutput 临时替换 stdout，返回恢复函数
func testSwapOutput(w io.Writer) func() {
	old := os.Stdout
	r, wpipe, _ := os.Pipe()
	os.Stdout = wpipe

	done := make(chan struct{})
	go func() {
		io.Copy(w, r)
		close(done)
	}()

	return func() {
		wpipe.Close()
		<-done
		os.Stdout = old
	}
}

/*
目的：
- 确保 Logger 接口完整实现
- 确保各级别方法可调用
- 确保 Field / Context 不 panic
*/

func TestLoggerBasic(t *testing.T) {
	buf := &bytes.Buffer{}

	// 临时替换 stdout（避免污染测试输出）
	old := testSwapOutput(buf)
	defer old()

	Init(Config{
		Level:   "debug",
		Format:  "json",
		Service: "test-service",
		Env:     "test",
		File:    false,
	})

	Debug("debug message", Str("k", "v"))
	Info("info message", Int("n", 1))
	Warn("warn message")
	Error("error message")
}

func TestLoggerWithErrorField(t *testing.T) {
	buf := &bytes.Buffer{}
	old := testSwapOutput(buf)
	defer old()

	Init(Config{
		Level:   "info",
		Format:  "json",
		Service: "test",
		Env:     "test",
	})

	err := context.DeadlineExceeded
	Error("with error", Err(err))

	if !bytes.Contains(buf.Bytes(), []byte("deadline exceeded")) {
		t.Fatalf("expected error message in log output")
	}
}

func TestLoggerWithContext(t *testing.T) {
	buf := &bytes.Buffer{}
	old := testSwapOutput(buf)
	defer old()

	Init(Config{
		Level:   "info",
		Format:  "json",
		Service: "ctx-test",
		Env:     "test",
	})

	ctx := context.Background()
	ctx = WithRequestID(ctx, "req-123")

	Ctx(ctx).Info("context log")

	if !bytes.Contains(buf.Bytes(), []byte("req-123")) {
		t.Fatalf("expected request_id in context log")
	}
}

func TestLoggerInterfaceCompliance(t *testing.T) {
	// 编译期接口校验（运行期无逻辑）
	var _ Logger = (*zeroLogger)(nil)
}
