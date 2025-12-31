package main

import (
	"api/internal/store"
	"net/http"

	"github.com/gin-gonic/gin"
)



func (app *application) getUsersHandler(c *gin.Context) {
	var query store.PaginatedUserQuery
	query.ParseFromContext(c)

	
	users,totalCount,err:=app.store.Users.GetUsers(c,query)
	if err != nil {
		
		app.InternalError(c,err)
		return
	}

	app.Success(c,http.StatusOK,gin.H{
		"data":        users,
		"total_count": totalCount,
	})
}