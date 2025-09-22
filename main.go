package main

import (
	"fmt"
	"io/ioutil"
	"os"
	"sort"
)

func main() {
	// Nama file yang akan dibaca
	filename := "text.txt"

	// Baca isi file
	content, err := ioutil.ReadFile(filename)
	if err != nil {
		fmt.Printf("Error membaca file %s: %v\n", filename, err)
		os.Exit(1)
	}

	// Konversi ke string
	text := string(content)

	// Map untuk menyimpan jumlah kemunculan setiap karakter
	charCount := make(map[string]int)

	// Hitung jumlah kemunculan setiap karakter
	for _, char := range text {
		charStr := string(char)
		// Skip karakter newline dan carriage return untuk tampilan yang lebih bersih
		if charStr != "\n" && charStr != "\r" {
			charCount[charStr]++
		}
	}

	// Tampilkan hasil
	fmt.Printf("Nama file: %s\n", filename)
	fmt.Println("-------------")
	fmt.Println("Statistik huruf:")
	fmt.Println("-------------")

	// Buat slice untuk menyimpan keys yang akan diurutkan
	var keys []string
	for key := range charCount {
		keys = append(keys, key)
	}

	// Urutkan keys secara alfabetis
	sort.Strings(keys)

	// Tampilkan hasil yang sudah diurutkan
	for _, key := range keys {
		fmt.Printf("%s: %d\n", key, charCount[key])
	}

	fmt.Println("-------------")
}
