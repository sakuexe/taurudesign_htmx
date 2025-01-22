package handlers

import (
	"net/http"
	"text/template"
)

type Todo struct {
	Id      int
	Message string
}

var data = map[string][]Todo{
	"Todos": {
		{Id: 1, Message: "this is a todo"},
		{Id: 2, Message: "this is another todo"},
	},
}

func TodoHandler(writer http.ResponseWriter, request *http.Request) {
	template := template.Must(template.ParseFiles("internal/templates/test.html"))
	template.Execute(writer, data)
}

func CreateHandler(writer http.ResponseWriter, request *http.Request) {
	message := request.PostFormValue("message")
	template := template.Must(template.ParseFiles("internal/templates/index.html"))

	newTodo := Todo{Id: len(data["Todos"]) + 1, Message: message}
	data["Todos"] = append(data["Todos"], newTodo)

	// render only the block called "todo-list-element" inside template
	template.ExecuteTemplate(writer, "todo-list-element", newTodo)
}
