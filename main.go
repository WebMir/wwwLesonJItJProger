package main

import (
	"fmt"
	"net/http"
	"html/template"
)

type User struct {
	Name                  string
	Age                   uint
	Money                 int
	Avg_grades, Happiness float64
	Hobbies []string
}

func (u User) getAllInfo() string {
	return fmt.Sprintf("User namt is: %s. He is %d and he is has money equal: %d", u.Name, u.Age, u.Money)
}
func home_page(w http.ResponseWriter, r *http.Request) {
	bob := User{"Bob", 25, -50, 4.2, 0.8, []string{"soccer", "Skate", "Dence"}}
	//fmt.Fprintf(w, "%s", bob.getAllInfo())
	tmpl, _ := template.ParseFiles("template/home_page.html")
	tmpl.Execute(w, bob)
}
func contacts_page(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, " Contacts page")
}
func handleRequest() {
	http.HandleFunc("/", home_page)
	http.HandleFunc("/contacts/", contacts_page)
	http.ListenAndServe(":8080", nil)
}

func main() {
	//	bob := User{name: "Bob", age: 25, money: -50, avg_grades: 4.2, happiness: 0.8}

	fmt.Println("Go рулит!")
	handleRequest()
}
