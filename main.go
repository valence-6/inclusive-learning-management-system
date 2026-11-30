package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

type Student struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Class string `json:"class"`
	Age   int    `json:"age"`
}

var students = []Student{
	{ID: 1, Name: "Valence Beatus", Class: "Form 4", Age: 17},
	{ID: 2, Name: "Asha Juma", Class: "Form 3", Age: 16},
	{ID: 3, Name: "Baraka John", Class: "Form 2", Age: 15},
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")
	fmt.Fprint(w, `
	<html><head><title>ILMS</title>
	<style>
		body{font-family:Arial;max-width:600px;margin:20px auto;padding:20px;background:#f0f4f8}
		h1{color:#1a73e8;text-align:center}
		.card{background:white;padding:15px;margin:10px 0;border-radius:10px;box-shadow:0 2px 5px #ccc}
		input,button{padding:10px;margin:5px 0;width:100%;border-radius:5px;border:1px solid #ccc}
		button{background:#1a73e8;color:white;border:none;font-weight:bold}
	</style></head>
	<body>
	<h1>Welcome to Inclusive Learning Management System 🎓</h1>
	<div class="card">
		<h3>Ongeza Mwanafunzi Mpya</h3>
		<input id="name" placeholder="Jina - mf: Neema Peter">
		<input id="class" placeholder="Darasa - mf: Form 1">
		<input id="age" type="number" placeholder="Umri - mf: 14">
		<button onclick="addStudent()">Ongeza Mwanafunzi</button>
	</div>
	<h3>Orodha ya Wanafunzi</h3>
	<div id="list">Inapakia...</div>
	<script>
		async function load(){
			let res = await fetch('/students');
			let data = await res.json();
			document.getElementById('list').innerHTML = data.map(s=>'<div class="card"><b>'+s.name+'</b><br>Darasa: '+s.class+' | Umri: '+s.age+'</div>').join('');
		}
		async function addStudent(){
			let s = {name: document.getElementById('name').value, class: document.getElementById('class').value, age: parseInt(document.getElementById('age').value)};
			await fetch('/students', {method:'POST', headers:{'Content-Type':'application/json'}, body: JSON.stringify(s)});
			alert('Mwanafunzi ameongezwa!');
			load();
		}
		load();
	</script></body></html>
	`)
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func studentsHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if r.Method == "POST" {
		var newStudent Student
		err := json.NewDecoder(r.Body).Decode(&newStudent)
		if err != nil {
			http.Error(w, "Invalid data", http.StatusBadRequest)
			return
		}
		newStudent.ID = len(students) + 1
		students = append(students, newStudent)
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(newStudent)
		return
	}
	json.NewEncoder(w).Encode(students)
}

func main() {
	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/health", healthHandler)
	http.HandleFunc("/students", studentsHandler)
	fmt.Println("Server running on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
