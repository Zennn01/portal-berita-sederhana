package controllers

import (
	"github.com/gin-gonic/gin"
	"jangkar-news/internal/services"
	"net/http"
	"strconv"
)

type AuthController struct{ Auth *services.AuthService }

func NewAuthController(a *services.AuthService) *AuthController { return &AuthController{a} }
func (ctl *AuthController) LoginPage(c *gin.Context) {
	c.HTML(http.StatusOK, "login.html", gin.H{"Title": "Login Admin"})
}
func (ctl *AuthController) Login(c *gin.Context) {
	u, ok := ctl.Auth.Login(c.PostForm("email"), c.PostForm("password"))
	if !ok {
		c.HTML(401, "login.html", gin.H{"Title": "Login Admin", "Error": "Email atau password salah"})
		return
	}
	c.SetCookie("admin_id", strconv.Itoa(int(u.ID)), 86400, "/", "", false, true)
	c.Redirect(302, "/admin/dashboard")
}
func (ctl *AuthController) Logout(c *gin.Context) {
	c.SetCookie("admin_id", "", -1, "/", "", false, true)
	c.Redirect(302, "/admin/login")
}
