# Go Commands – Panduan Dasar

Dokumentasi ini berisi kumpulan perintah dasar Go (Golang) yang sering digunakan dalam proses pengembangan aplikasi, mulai dari inisialisasi project, pengelolaan dependency, menjalankan program, testing, hingga proses build.

## Daftar Isi

1. [go mod init](#1-go-mod-init)
2. [go run](#2-go-run)
3. [go test](#3-go-test)
4. [go build](#4-go-build)
5. [go get](#5-go-get)
6. [go mod download](#6-go-mod-download)
7. [go mod tidy](#7-go-mod-tidy)
8. [Alur Penggunaan Perintah Go](#8-alur-penggunaan-perintah-go)

---

## 1. `go mod init`

### Pengertian

`go mod init` digunakan untuk menginisialisasi Go Module pada sebuah project.

Go Module merupakan sistem pengelolaan dependency pada Go. Melalui Go Module, kita dapat menentukan identitas module, mengelola versi dependency, dan memastikan project dapat dibangun dengan dependency yang sesuai.

Perintah ini akan menghasilkan file `go.mod` pada direktori project.

### Sintaks

```bash
go mod init <module-path>
```

### Contoh penggunaan

```bash
go mod init belajar-golang
```

Atau jika project akan disimpan pada repository:

```bash
go mod init github.com/username/belajar-golang
```

### Hasil

Go akan membuat file `go.mod`:

```go
module belajar-golang

go 1.XX
```

Nilai `1.XX` akan mengikuti versi Go yang digunakan saat inisialisasi.

### Kapan digunakan?

- Ketika membuat project Go baru.
- Ketika project belum memiliki file `go.mod`.
- Sebagai langkah awal sebelum menggunakan dependency eksternal.

**Catatan:** Jalankan perintah ini dari direktori utama (root directory) project.

---

## 2. `go run`

### Pengertian

`go run` digunakan untuk mengompilasi dan menjalankan program Go secara langsung tanpa perlu menghasilkan executable secara permanen di direktori project.

Perintah ini sangat berguna selama proses pengembangan karena kita dapat langsung melihat hasil eksekusi program.

### Sintaks

```bash
go run <file.go>
```

### Contoh penggunaan

Misalnya terdapat file `main.go`:

```go
package main

import "fmt"

func main() {
    fmt.Println("Hello, Golang!")
}
```

Jalankan dengan:

```bash
go run main.go
```

Output:

```text
Hello, Golang!
```

Kita juga dapat menjalankan seluruh package pada direktori saat ini:

```bash
go run .
```

### Kapan digunakan?

- Ketika sedang mengembangkan program.
- Ketika ingin mencoba kode tanpa menghasilkan executable.
- Ketika ingin menguji perubahan kode secara cepat.

**Catatan:** `go run` tetap melakukan proses kompilasi, tetapi executable yang dihasilkan dikelola oleh Go dan tidak disimpan sebagai binary permanen di direktori project.

---

## 3. `go test`

### Pengertian

`go test` digunakan untuk menjalankan automated test pada project Go.

Go memiliki framework testing bawaan melalui package `testing`, sehingga kita tidak harus memasang library tambahan untuk membuat unit test dasar.

File pengujian harus memiliki akhiran `_test.go`.

### Sintaks

```bash
go test
```

### Contoh penggunaan

Misalnya terdapat file `calculator.go`:

```go
package main

func Add(a, b int) int {
    return a + b
}
```

Kemudian buat file `calculator_test.go`:

```go
package main

import "testing"

func TestAdd(t *testing.T) {
    result := Add(2, 3)

    if result != 5 {
        t.Errorf("Expected 5, got %d", result)
    }
}
```

Jalankan pengujian:

```bash
go test
```

Output ketika pengujian berhasil:

```text
PASS
ok      belajar-golang
```

### Variasi perintah

**a. Menampilkan detail hasil pengujian**

```bash
go test -v
```

Opsi `-v` (verbose) menampilkan detail setiap test yang dijalankan.

**b. Menjalankan test seluruh package secara rekursif**

```bash
go test ./...
```

**c. Menjalankan test tertentu**

```bash
go test -run TestAdd
```

**d. Menampilkan code coverage**

```bash
go test -cover
```

**e. Menghasilkan laporan coverage**

```bash
go test -coverprofile=coverage.out
```

Kemudian tampilkan laporan:

```bash
go tool cover -func=coverage.out
```

### Kapan digunakan?

- Ketika membuat atau mengubah fungsi.
- Ketika ingin memastikan kode berjalan sesuai ekspektasi.
- Sebelum melakukan build atau mengintegrasikan perubahan kode.
- Untuk mengukur test coverage project.

---

## 4. `go build`

### Pengertian

`go build` digunakan untuk mengompilasi source code Go menjadi executable binary.

Berbeda dengan `go run`, perintah ini dapat menghasilkan file executable yang dapat dijalankan secara langsung tanpa menjalankan perintah `go run` lagi.

### Sintaks

```bash
go build
```

### Contoh penggunaan

Misalnya project memiliki struktur:

```text
belajar-golang/
├── go.mod
└── main.go
```

Jalankan:

```bash
go build
```

Pada Windows, hasilnya berupa:

```text
belajar-golang.exe
```

Pada Linux dan macOS, hasilnya berupa executable tanpa ekstensi `.exe`.

Jalankan executable pada Windows:

```powershell
.\belajar-golang.exe
```

### Variasi perintah

**a. Menentukan nama executable**

```bash
go build -o aplikasi.exe
```

**b. Build seluruh package**

```bash
go build ./...
```

Perintah ini mengompilasi seluruh package yang ditemukan, tetapi tidak menghasilkan satu executable gabungan untuk seluruh package.

**c. Build untuk platform tertentu**

```bash
GOOS=linux GOARCH=amd64 go build -o aplikasi
```

Untuk Windows PowerShell:

```powershell
$env:GOOS="linux"
$env:GOARCH="amd64"
go build -o aplikasi
```

### Kapan digunakan?

- Ketika ingin menghasilkan executable aplikasi.
- Ketika mempersiapkan aplikasi untuk deployment.
- Ketika ingin memastikan source code dapat dikompilasi.
- Ketika ingin melakukan cross-compilation untuk sistem operasi atau arsitektur berbeda.

---

## 5. `go get`

### Pengertian

`go get` digunakan untuk menambahkan, memperbarui, atau mengubah versi dependency pada Go Module.

Dependency merupakan package atau library eksternal yang digunakan oleh project.

Perintah ini akan memperbarui informasi dependency pada `go.mod` dan `go.sum` sesuai kebutuhan.

### Sintaks

```bash
go get <module-path>
```

### Contoh penggunaan

Misalnya ingin menggunakan library Gin:

```bash
go get github.com/gin-gonic/gin
```

Go akan menambahkan dependency Gin beserta dependency lain yang dibutuhkannya.

Contoh isi `go.mod`:

```go
module belajar-golang

go 1.XX

require github.com/gin-gonic/gin vX.Y.Z
```

Versi sebenarnya akan mengikuti versi yang tersedia ketika perintah dijalankan.

### Variasi perintah

**a. Menggunakan versi tertentu**

```bash
go get github.com/gin-gonic/gin@v1.10.0
```

**b. Memperbarui dependency**

```bash
go get -u github.com/gin-gonic/gin
```

**c. Menghapus atau menurunkan dependency dari module graph**

```bash
go get github.com/gin-gonic/gin@none
```

### Kapan digunakan?

- Ketika ingin menambahkan library eksternal.
- Ketika ingin memperbarui versi dependency.
- Ketika ingin menggunakan versi dependency tertentu.

**Catatan:** Sejak Go 1.17, `go get` difokuskan pada pengelolaan dependency di `go.mod`. Untuk mengunduh dan menjalankan executable Go dari suatu package, gunakan `go install`.

---

## 6. `go mod download`

### Pengertian

`go mod download` digunakan untuk mengunduh dependency yang tercantum dalam Go Module ke module cache lokal.

Perintah ini membantu memastikan dependency project sudah tersedia di komputer sebelum proses pengembangan atau build dilakukan.

### Sintaks

```bash
go mod download
```

### Contoh penggunaan

Misalnya project memiliki dependency berikut:

```go
module belajar-golang

go 1.XX

require github.com/gin-gonic/gin v1.10.0
```

Jalankan:

```bash
go mod download
```

Go akan mengunduh dependency yang diperlukan berdasarkan informasi module.

### Variasi perintah

**a. Mengunduh dependency tertentu**

```bash
go mod download github.com/gin-gonic/gin
```

**b. Mengunduh dependency dengan versi tertentu**

```bash
go mod download github.com/gin-gonic/gin@v1.10.0
```

### Kapan digunakan?

- Ketika pertama kali mendapatkan source code project dari repository.
- Ketika ingin memastikan dependency tersedia di module cache.
- Ketika menyiapkan lingkungan pengembangan atau build.

**Catatan:** `go mod download` tidak sama dengan `go get`. `go mod download` berfokus pada pengunduhan module, sedangkan `go get` mengelola versi dependency dalam module.

---

## 7. `go mod tidy`

### Pengertian

`go mod tidy` digunakan untuk merapikan dan menyelaraskan dependency project berdasarkan package yang digunakan dalam source code.

Perintah ini akan:

1. Menambahkan dependency yang dibutuhkan tetapi belum tercatat di `go.mod`.
2. Menghapus dependency yang tidak lagi diperlukan.
3. Memperbarui informasi dependency dalam `go.sum`.
4. Memastikan dependency untuk package yang digunakan dalam test juga diperhitungkan.

### Sintaks

```bash
go mod tidy
```

### Contoh penggunaan

Misalnya kita menggunakan library Gin pada `main.go`:

```go
package main

import "github.com/gin-gonic/gin"

func main() {
    router := gin.Default()

    router.GET("/", func(c *gin.Context) {
        c.JSON(200, gin.H{
            "message": "Hello, Golang!",
        })
    })

    router.Run(":8080")
}
```

Namun, dependency Gin belum tercatat di `go.mod`.

Jalankan:

```bash
go mod tidy
```

Go akan menganalisis import pada source code dan memperbarui dependency yang diperlukan.

### Kapan digunakan?

- Setelah menambahkan atau menghapus import.
- Setelah menambahkan atau menghapus package.
- Sebelum melakukan commit perubahan dependency.
- Ketika ingin memastikan `go.mod` dan `go.sum` tetap konsisten dengan source code.

**Catatan:** `go mod tidy` dapat mengunduh module yang diperlukan selama proses analisis dependency.

---

## 8. Alur Penggunaan Perintah Go

Berikut contoh alur penggunaan perintah Go dalam pengembangan project baru.

### Tahap 1 – Inisialisasi Project

Buat direktori project:

```bash
mkdir belajar-golang
cd belajar-golang
```

Inisialisasi Go Module:

```bash
go mod init belajar-golang
```

### Tahap 2 – Membuat dan Menjalankan Program

Buat file `main.go`, kemudian jalankan:

```bash
go run main.go
```

### Tahap 3 – Menambahkan Dependency

Jika membutuhkan library eksternal:

```bash
go get github.com/gin-gonic/gin
```

Setelah mengubah atau menambahkan import, rapikan dependency:

```bash
go mod tidy
```

### Tahap 4 – Mengembangkan dan Menguji Program

Jalankan seluruh test:

```bash
go test ./...
```

Tampilkan detail hasil test:

```bash
go test -v ./...
```

### Tahap 5 – Build Aplikasi

Kompilasi aplikasi:

```bash
go build
```

Jika ingin menentukan nama executable:

```bash
go build -o aplikasi.exe
```

### Tahap 6 – Mengunduh Dependency pada Komputer Lain

Ketika project sudah di-clone dari repository:

```bash
go mod download
```

Kemudian jalankan:

```bash
go run .
```

---

## 9. Ringkasan Perintah Go

| Perintah | Fungsi Utama |
|---|---|
| `go mod init` | Menginisialisasi Go Module. |
| `go run` | Mengompilasi dan menjalankan program. |
| `go test` | Menjalankan automated test. |
| `go build` | Mengompilasi program menjadi executable. |
| `go get` | Menambahkan atau memperbarui dependency. |
| `go mod download` | Mengunduh dependency ke module cache. |
| `go mod tidy` | Merapikan dan menyelaraskan dependency. |

## 10. Referensi

Dokumentasi resmi Go:

- [Getting Started - Go](https://go.dev/doc/tutorial/getting-started)
- [Go Modules Reference](https://go.dev/ref/mod)
- [Command go - Go Documentation](https://pkg.go.dev/cmd/go)
- [Go Testing](https://go.dev/doc/tutorial/add-a-test)
- [How to Write Go Code](https://go.dev/doc/code)

---

*Dokumentasi ini dibuat sebagai catatan pembelajaran dasar Golang dan dapat dikembangkan seiring bertambahnya pemahaman mengenai Go Modules, package management, testing, dan deployment.*
