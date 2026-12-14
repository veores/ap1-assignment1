package main

import (
	"fmt"
)

type Book struct {
	ID        int
	Title     string
	Year      int
	Available bool
}

func Filter(books []Book, keep func(Book) bool) []Book {
	result := []Book{}
	for _, b := range books {
		if keep(b) {
			result = append(result, b)
		}
	}
	return result
}

func Paginate(books []Book, page, size int) ([]Book, int, error) {
	if page < 1 || size < 1 {
		return nil, 0, fmt.Errorf("page and size must be positive, got page=%d size=%d", page, size)
	}

	total := len(books) / size
	if len(books)%size != 0 {
		total++
	}
	if total == 0 {
		total = 1
	}
	if page > total {
		return nil, total, fmt.Errorf("page %d out of range 1-%d", page, total)
	}

	lo := (page - 1) * size
	hi := len(books)
	if size < hi-lo {
		hi = lo + size
	}

	// Full slice expression: capacity becomes hi-lo, so append on the page
	// allocates a new array and cannot overwrite the next book in books.
	return books[lo:hi:hi], total, nil
}

func RemoveByID(books []Book, id int) ([]Book, bool) {
	result := make([]Book, 0, len(books))
	found := false
	for _, b := range books {
		if b.ID == id {
			found = true
			continue
		}
		result = append(result, b)
	}
	return result, found
}

func InsertAt(books []Book, i int, b Book) ([]Book, error) {
	if i < 0 || i > len(books) {
		return nil, fmt.Errorf("index %d out of range 0-%d", i, len(books))
	}
	result := make([]Book, 0, len(books)+1)
	result = append(result, books[:i]...)
	result = append(result, b)
	result = append(result, books[i:]...)
	return result, nil
}

func ids(books []Book) []int {
	result := make([]int, 0, len(books))
	for _, b := range books {
		result = append(result, b.ID)
	}
	return result
}

func main() {
	books := []Book{
		{1, "The Gopher's Handbook", 2026, true},
		{2, "Concurrency in Practice", 2019, false},
		{3, "Web Apps with Gin", 2024, true},
		{4, "Databases for Gophers", 2021, true},
		{5, "Testing in Go", 2018, true},
		{6, "Clean Go Code", 2023, false},
		{7, "Go Patterns", 2025, true},
	}

	recent := Filter(books, func(b Book) bool {
		return b.Available && b.Year >= 2020
	})
	fmt.Println("available since 2020:", ids(recent))

	for page := 1; page <= 4; page++ {
		items, total, err := Paginate(books, page, 3)
		if err != nil {
			fmt.Println("error:", err)
			continue
		}
		fmt.Printf("page %d/%d: %v\n", page, total, ids(items))
	}

	if _, _, err := Paginate(books, 1, 0); err != nil {
		fmt.Println("error:", err)
	}

	first, _, err := Paginate(books, 1, 3)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	first = append(first, Book{ID: 99})
	fmt.Println("after append to page 1, books[3].ID =", books[3].ID, "| page:", ids(first))

	removed, found := RemoveByID(books, 4)
	fmt.Println("remove 4:", ids(removed), found, "| original:", ids(books))

	_, found = RemoveByID(books, 42)
	fmt.Println("remove 42 found:", found)

	inserted, err := InsertAt(books, 0, Book{ID: 8})
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println("insert at 0:", ids(inserted))

	if _, err := InsertAt(books, 9, Book{ID: 8}); err != nil {
		fmt.Println("error:", err)
	}
}
