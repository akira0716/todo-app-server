package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func GetIndexHandler(c *gin.Context) {
	c.HTML(http.StatusOK, "index.html", gin.H{
		"title": "Todoアプリ",
	})
}

func GetFrontendDocHandler(c *gin.Context) {
	c.HTML(http.StatusOK, "frontend-doc.html", gin.H{
		"title": "Todoアプリ フロントエンド設計書",
	})
}

func GetBackendDocHandler(c *gin.Context) {
	c.HTML(http.StatusOK, "backend-doc.html", gin.H{
		"title": "Todoアプリ APIドキュメント",
	})
}

func GetTestHandler(c *gin.Context) {
	c.HTML(http.StatusOK, "test.html", gin.H{
		"title": "Todoアプリリクエストテスト",
	})
}
