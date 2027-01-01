package main

import "fmt"

func main() {
	// Ini komentar 1 baris
	// fmt.Println("Ini tidak akan dijalankan")
	/*
	  Ini komentar multi baris
	  1. Ini komentar baris pertama
	  2. Ini komentar baris kedua
	*/

	fmt.Println("Hello, World!")
	fmt.Println("Halo", "Dunia!", "Ini saya")

	//===== Latihan Variabel =====

	//1. Teknik manifest typing (tipe variabelnya disebutkan)
	var firstName string = "John"
	var lastName string

	lastName = "Wick"
	fmt.Printf("Halo, %s %s!\n", firstName, lastName)

	//2. Teknik type inference (menggunakan simbol walrus (:=) untuk deklarasi awal tanpa menyebutkan tipe datanya)
	senjata := "Glock"
	senjata = "Senapan M16"
	fmt.Printf("Senjata yang akan Anda gunakan adalah %s\n", senjata)

	//3. Deklarasi multi variabel
	one, isFriday, twoPointTwo, say := 1, true, 2.2, "Halo"
	fmt.Printf("Nilai one: %d\n", one)
	fmt.Printf("Nilai isFriday: %v\n", isFriday)
	fmt.Printf("Nilai twoPointTwo: %.1f\n", twoPointTwo)
	fmt.Printf("Nilai say: %s\n", say)

	//4. Menggunakan variabel underscore (_) untuk mengabaikan nilai variabel yang tidak digunakan
	_ = "Belajar golang"
	_ = 100
	_ = 3.14

	//5. Simultaneous assignment (penugasan bersamaan). Go mengevaluasi yang ada di sisi kanan terlebih dahulu, kemudian menugaskan hasilnya ke variabel di sisi kiri.
	i, j := 3, 1
	i, j = i+j, i
	fmt.Printf("Nilai i: %d\n", i)
	fmt.Printf("Nilai j: %d\n", j)
}
