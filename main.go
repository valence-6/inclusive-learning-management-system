package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"sync"
)

type Student struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Class string `json:"class"`
	Age   int    `json:"age"`
}

var (
	students = []Student{
		{ID: 1, Name: "Valence Beatus Kazaward", Class: "Form Four", Age: 17},
	}
	nextID = 2
	mu     sync.Mutex
)

func main() {
	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/students", studentsHandler)
	http.HandleFunc("/students/delete", deleteHandler)
	fmt.Println("Server running on http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprint(w, `<!DOCTYPE html><html><head><meta charset="UTF-8"><title>ILMS</title>
	<style>body{font-family:sans-serif;max-width:600px;margin:20px auto;padding:20px}input,button{padding:10px;margin:5px 0;width:100%;box-sizing:border-box}button{background:#2563eb;color:white;border:none;cursor:pointer}li{display:flex;justify-content:space-between;align-items:center;background:#f1f5f9;padding:10px;margin:5px 0;border-radius:8px}.del{background:#ef4444;width:auto;padding:5px 10px}</style>
	</head><body><h1>🎓 Inclusive Learning Management System</h1>
	<h3>Add Student</h3>
	<input id="name" placeholder="Name"><input id="class" placeholder="Class e.g Form Two"><input id="age" type="number" placeholder="Age"><button onclick="addStudent()">Add Student</button>
	<h3>Search</h3><input id="search" placeholder="Tafuta jina..." oninput="loadStudents()">
	<h3>Student List</h3><ul id="list"></ul>
	<script>
	async function loadStudents(){
		let q = document.getElementById('search').value;
		let res = await fetch('/students?search='+encodeURIComponent(q));
		let data = await res.json();
		let list = document.getElementById('list');
		list.innerHTML = '';
		data.forEach(s=>{
			let li = document.createElement('li');
			li.innerHTML = '<span><b>'+s.name+'</b> - '+s.class+' - Age '+s.age+'</span>';
			let btn = document.createElement('button');
			btn.textContent='Futa'; btn.className='del';
			btn.onclick=async()=>{ await fetch('/students/delete?id='+s.id,{method:'POST'}); loadStudents(); };
			li.appendChild(btn); list.appendChild(li);
		});
	}
	async function addStudent(){
		let name=document.getElementById('name').value;
		let cls=document.getElementById('class').value;
		let age=parseInt(document.getElementById('age').value);
		if(!name||!cls||!age){alert('Jaza vyote!');return;}
		await fetch('/students',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({name,class:cls,age})});
		document.getElementById('name').value='';document.getElementById('class').value='';document.getElementById('age').value='';
		loadStudents();
	}
	loadStudents();
	</script></body></html>`)
}

func studentsHandler(w http.ResponseWriter, r *http.Request) {
	mu.Lock(); defer mu.Unlock()
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if r.Method == "GET" {
		search := strings.ToLower(r.URL.Query().Get("search"))
		var out []Student
		for _, s := range students {
			if search == "" || strings.Contains(strings.ToLower(s.Name), search) {
				out = append(out, s)
			}
		}
		if out == nil { out = []Student{} }
		json.NewEncoder(w).Encode(out)
		return
	}
	if r.Method == "POST" {
		var s Student
		json.NewDecoder(r.Body).Decode(&s)
		s.ID = nextID; nextID++
		students = append(students, s)
		json.NewEncoder(w).Encode(s)
		return
	}
}

func deleteHandler(w http.ResponseWriter, r *http.Request) {
	mu.Lock(); defer mu.Unlock()
	idStr := r.URL.Query().Get("id")
	id, _ := strconv.Atoi(idStr)
	var newList []Student
	for _, s := range students {
		if s.ID != id { newList = append(newList, s) }
	}
	students = newList
	w.Write([]byte("deleted"))
}
