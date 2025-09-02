# 🔍 Linear Search vs Binary Search (Go)

This is a simple project in **Go** to compare **Simple Search** and **Binary Search**.

The idea comes from the book *"Grokking Algorithms"* 📘 and shows how algorithm choice can drastically change performance.

---

## 🚀 How to Run

```bash
go run main.go
````

Run benchmarks:

```bash
go test -bench=. -benchmem
```

---

## 📊 Results

On a dataset of 1,000,000 elements:

* **Binary Search:** \~41 ns/op 🚀
* **Linear Search (ordered):** \~69 ms/op 🐢
* **Linear Search (unordered):** \~72 ms/op 🐌

👉 Binary Search is over **1,000,000x faster** than Linear Search.

---

## 🧑‍💻 Author

Mahdi – Learning Go & sharing my first algorithms project! - https://www.linkedin.com/in/mahdi-shams/
