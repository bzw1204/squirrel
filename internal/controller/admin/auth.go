package admin

import (
	"net/http"

	"github.com/bzw1204/squirrel/internal/controller/dto"
	"github.com/bzw1204/squirrel/internal/database"
	"github.com/bzw1204/squirrel/internal/manager"
	"github.com/bzw1204/squirrel/pkg/auth"
	"github.com/bzw1204/squirrel/pkg/errors"
	"github.com/labstack/echo/v5"
	"golang.org/x/crypto/bcrypt"
)

type AuthAPI struct {
	mgr        *manager.Manager
	jwtService *auth.JWTService
}

func NewAuthAPI(m *manager.Manager, jwtService *auth.JWTService) *AuthAPI {
	return &AuthAPI{
		mgr:        m,
		jwtService: jwtService,
	}
}

func (api *AuthAPI) RegisterRoutes(g *echo.Group) {
	g.POST("/login", api.Login)
	g.POST("/refresh", api.RefreshToken)
}

func (api *AuthAPI) Login(c *echo.Context) error {
	var req dto.LoginRequest
	if err := c.Bind(&req); err != nil {
		return errors.ErrInvalidParam.WithError(err)
	}

	// 查询用户
	var user database.User
	if err := api.mgr.DB().Where("username = ?", req.Username).First(&user).Error; err != nil {
		return errors.ErrUnauthorized.WithError(err)
	}

	// 验证密码
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		return errors.ErrUnauthorized.WithError(err)
	}

	// 生成 Token
	token, err := api.jwtService.GenerateToken(user.ID, user.Username)
	if err != nil {
		return errors.Wrap(err, errors.CodeInternalError, "生成Token失败")
	}

	return c.JSON(http.StatusOK, dto.Success(dto.LoginResponse{
		Token:     token,
		ExpiresIn: 86400,
		User: dto.UserInfo{
			ID:       user.ID,
			Username: user.Username,
			Nickname: user.NickName,
		},
	}))
}

func (api *AuthAPI) RefreshToken(c *echo.Context) error {
	claims := c.Get("user")
	if claims == nil {
		return errors.ErrUnauthorized
	}

	customClaims, ok := claims.(*auth.Claims)
	if !ok {
		return errors.ErrUnauthorized
	}

	// 生成新Token
	token, err := api.jwtService.GenerateToken(customClaims.UserID, customClaims.Username)
	if err != nil {
		return errors.Wrap(err, errors.CodeInternalError, "刷新Token失败")
	}

	return c.JSON(http.StatusOK, dto.Success(map[string]interface{}{
		"token":      token,
		"expires_in": 86400,
	}))
}
