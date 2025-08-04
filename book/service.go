package book

import "fmt"

type Service interface {
	ServiceFindAll() ([]Book, error)
	ServiceFindById(ID int) (Book, error)
	ServiceCreate(bookRequest BookRequest) (Book, error)
	ServiceUpdate(ID int, bookRequest BookRequestUpdate) (Book, error)
	ServiceDelete(ID int) (Book, error)
}

type service struct {
	repository Repository
}

func NewService(repository Repository) *service {
	return &service{repository}
}

func (s *service) ServiceFindAll() ([]Book, error) {
	book, err := s.repository.FindAll()
	return book, err
}

func (s *service) ServiceFindById(ID int) (Book, error) {
	book, err := s.repository.FindById(ID)
	return book, err
}

func (s *service) ServiceCreate(bookRequest BookRequest) (Book, error) {
	price, _ := bookRequest.Price.Int64()

	book := Book{
		Title: bookRequest.Title,
		Price: int(price),
	}

	newBook, err := s.repository.Create(book)

	return newBook, err
}

func (s *service) ServiceUpdate(ID int, bookRequest BookRequestUpdate) (Book, error) {
	book, err := s.repository.FindById(ID)
	if err != nil {
		panic(err)
	}

	price, _ := bookRequest.Price.Int64()

	book.Title = bookRequest.Title
	book.Price = int(price)

	updateBook, err := s.repository.Update(book)

	return updateBook, err
}

func (s *service) ServiceDelete(ID int) (Book, error) {
	book, err := s.repository.FindById(ID)
	if err != nil {
		return Book{}, fmt.Errorf("data buku tidak ditemukan")
	}

	if book.ID == 0 {
		return Book{}, fmt.Errorf("data buku tidak ditemukan")
	}

	deleteBook, err := s.repository.Delete(book)
	if err != nil {
		return Book{}, err
	}

	return deleteBook, nil
}
