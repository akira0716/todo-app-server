package models

type Todo struct {
	ID        int    `json:"id"`
	Title     string `json:"title"`
	Completed bool   `json:"completed"`
}

var TodosData = []Todo{
	{ID: 1, Title: "Reactの学習", Completed: true},
	{ID: 2, Title: "Go言語の学習", Completed: false},
	{ID: 3, Title: "牛乳を買う", Completed: false},
}

var SequenceNo int = 4
