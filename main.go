package main

import(
	"fmt"
	"github.com/gorilla/mux"
	"log"
	"net/http"
	"math/rand"
	"encoding/json"
	"strconv"
)

type Movie struct{
	Id string `json: "id"`
	Name string `json: "name"`
	Director *Director `json: "director"`
}

type Director struct{
	FirstName string `json: "firstname"`
	LastName string `json: "lastname"`
}

var Movies []Movie

func getAllmovies(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type","application/json")
	json.NewEncoder(w).Encode(Movies)
}

func getById(w http.ResponseWriter,r *http.Request) {
	w.Header().Set("Content-Type","application/json")
	params:= mux.Vars(r)
	for _,item := range Movies {
		if item.Id==params["id"] {
			json.NewEncoder(w).Encode(item)
			return
		}
	}
}

func deleteMovie(w http.ResponseWriter,r *http.Request){
	params:= mux.Vars(r)
	w.Header().Set("Content-Type","application/json")
	for index,item:= range Movies {
		if item.Id==params["id"] {
			Movies= append(Movies[:index],Movies[index+1:]...)
			break;
		}
	}
	json.NewEncoder(w).Encode(Movies)
}

func CreateMovie(w http.ResponseWriter,r *http.Request){
	w.Header().Set("Content-Type","application/json")
	var movie Movie
	movie.Id= strconv.Itoa(rand.Intn(100000))
	_=json.NewDecoder(r.Body).Decode(&movie)
	Movies= append(Movies, movie)
	json.NewEncoder(w).Encode(Movies)
}

func updateMovie(w http.ResponseWriter,r *http.Request){
	params:= mux.Vars(r)
	for index,item:= range Movies{
		if item.Id==params["id"] {
			Movies= append(Movies[:index],Movies[index+1:]...)
			var movie Movie
			movie.Id= strconv.Itoa(rand.Intn(100000))
			_=json.NewDecoder(r.Body).Decode(&movie)
			Movies=append(Movies, movie)
			break
		}
	}
	json.NewEncoder(w).Encode(Movies)
}

func main(){
	r:=mux.NewRouter()
	Movies = append(Movies, Movie{Id: "1" , Name: "One" , Director: &Director{FirstName: "a" , LastName: "b"}})
	Movies = append(Movies, Movie{Id: "2" , Name: "Two" , Director: &Director{FirstName: "c" , LastName: "d"}})
	r.HandleFunc("/movie",getAllmovies).Methods("GET")
	r.HandleFunc("/movie/{id}",getById).Methods("GET")
	r.HandleFunc("/movie/{id}",updateMovie).Methods("PUT")
	r.HandleFunc("/movie",CreateMovie).Methods("POST")
	r.HandleFunc("/movie/{id}",deleteMovie).Methods("DELETE")

	fmt.Println("Starting the server at port 8000")
	log.Fatal(http.ListenAndServe(":8000",r))

}