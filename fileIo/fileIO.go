package fileio

import "os"

type Page struct {
	Title string
	Body  []byte
}

func (p *Page) Save() error {
	filename := p.Title + ".txt"
	return os.WriteFile(filename, p.Body, 0600)
}

func (p *Page) Read(title string) (*Page, error) {
	filename := title + ".txt"
	data, _ := os.ReadFile(filename)
	return &Page{
		Title: title,
		Body:  data,
	}, nil
}
