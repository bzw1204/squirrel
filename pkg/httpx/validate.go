package httpx

import (
	"errors"
	"fmt"
	"net"
	"time"
)

func (this *Server) validate() error {
	// 校验端口或地址必须设置一个
	if this.config.Address == "" && this.config.Port <= 0 {
		return errors.New("port or address must be set")
	}

	// 校验端口范围（1-65535），只有当 Port > 0 时才校验
	if this.config.Port > 0 && (this.config.Port < 1 || this.config.Port > 65535) {
		return fmt.Errorf("invalid port: %d, must be between 1 and 65535", this.config.Port)
	}

	// 如果设置了 Address，尝试解析验证格式
	if this.config.Address != "" {
		_, _, err := net.SplitHostPort(this.config.Address)
		if err != nil {
			return fmt.Errorf("invalid address format: %s, error: %w", this.config.Address, err)
		}
	}

	// 校验超时时间必须大于 0
	if this.config.ReadTimeout < 0 {
		return errors.New("read timeout must be >= 0")
	}
	if this.config.WriteTimeout < 0 {
		return errors.New("write timeout must be >= 0")
	}
	if this.config.IdleTimeout < 0 {
		return errors.New("idle timeout must be >= 0")
	}

	// 建议：超时时间不应该太小（可选校验，这里只做警告性校验）
	const minTimeout = 1 * time.Second
	if this.config.ReadTimeout > 0 && this.config.ReadTimeout < minTimeout {
		// 这里不返回错误，只是建议，因为有些场景可能需要很短的超时
		// 如果需要严格校验，可以取消注释下面的代码
		// return fmt.Errorf("read timeout %v is too small, minimum recommended: %v", this.config.ReadTimeout, minTimeout)
	}
	if this.config.WriteTimeout > 0 && this.config.WriteTimeout < minTimeout {
		// return fmt.Errorf("write timeout %v is too small, minimum recommended: %v", this.config.WriteTimeout, minTimeout)
	}
	if this.config.IdleTimeout > 0 && this.config.IdleTimeout < minTimeout {
		// return fmt.Errorf("idle timeout %v is too small, minimum recommended: %v", this.config.IdleTimeout, minTimeout)
	}
	return nil
}
