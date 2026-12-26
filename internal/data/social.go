package data

type socialsFile struct {
	Socials Socials `json:"socials"`
}

type Socials struct {
	Portfolio string `json:"portfolio"`
	YouTube   string `json:"youtube"`
	Instagram string `json:"instagram"`
	GitHub    string `json:"github"`
	X         string `json:"x"`
	Fab       string `json:"fab"`
}
