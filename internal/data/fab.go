package data

type Fab map[string]FabProduct

type FabProduct struct {
	ProductName string `json:"product_name"`
	ProductDesc string `json:"product_desc"`
	ThumbLink   string `json:"thumb_link"`
	ProductURL  string `json:"product_url"`
	DocURL      string `json:"doc_url"`
}
