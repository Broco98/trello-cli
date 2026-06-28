package trello

type Board struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type List struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	IDBoard string `json:"idBoard"`
}

type Label struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Color string `json:"color"`
}

type Card struct {
	ID     string  `json:"id"`
	Name   string  `json:"name"`
	Desc   string  `json:"desc"`
	Due    string  `json:"due"`
	IDList string  `json:"idList"`
	Labels []Label `json:"labels"`
}

type Comment struct {
	ID   string `json:"id"`
	Text string `json:"text"`
}

type Member struct {
	ID       string `json:"id"`
	Username string `json:"username"`
	FullName string `json:"fullName"`
}
