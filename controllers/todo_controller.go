package controllers

import (
	"fmt"
	"net/http"
	"strconv"
	"todo-app-server/models"

	"github.com/gin-gonic/gin"
)

func GetTodosHandler(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, models.TodosData)
}

func CreateTodoHandler(ctx *gin.Context) {
	var newTodo models.Todo
	if err := ctx.ShouldBindJSON(&newTodo); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// IDの付与
	newTodo.ID = models.SequenceNo
	// SequenceNoの更新
	models.SequenceNo++

	models.TodosData = append(models.TodosData, newTodo)
	ctx.JSON(http.StatusCreated, newTodo)
}

type UpdateTodoRequest struct {
	Completed bool `json:"completed"`
}

func UpdateTodoHandler(ctx *gin.Context) {
	// URLからIDを取得
	idStr := ctx.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}
	fmt.Print(id)

	var updatedTodo UpdateTodoRequest
	if err := ctx.ShouldBindJSON(&updatedTodo); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	fmt.Print(updatedTodo)

	// 更新対象を探す
	for i, todo := range models.TodosData {
		// IDが一致するデータの更新を行う
		if todo.ID == id {
			models.TodosData[i].Completed = updatedTodo.Completed
			ctx.JSON(http.StatusOK, todo)
			return
		}
	}

	// 更新対象が見つからなかった場合
	ctx.JSON(http.StatusNotFound, gin.H{"error": "Todo not found"})
}

func DeleteTodoHandler(ctx *gin.Context) {
	// URLからIDを取得
	idStr := ctx.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	// 削除対象を探す
	for i, todo := range models.TodosData {
		if todo.ID == id {
			// スライスから削除
			models.TodosData = append(models.TodosData[:i], models.TodosData[i+1:]...)
			ctx.JSON(http.StatusOK, gin.H{"message": "Todo deleted successfully"})
			return
		}
	}

	// 削除対象が見つからなかった場合
	ctx.JSON(http.StatusNotFound, gin.H{"error": "Todo not found"})
}
