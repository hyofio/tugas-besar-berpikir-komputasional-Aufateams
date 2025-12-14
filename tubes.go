package main

import (
	"bufio"
	"fmt"
	"os"
)

type Tugas struct {
	ID        int
	Deskripsi string
	Selesai   bool
}

var daftarTugas []Tugas
var idCounter = 1

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Println("\n=== TO-DO LIST ===")
		fmt.Println("1. Lihat Tugas")
		fmt.Println("2. Tambah Tugas")
		fmt.Println("3. Tandai Selesai")
		fmt.Println("4. Keluar")
		fmt.Print("Pilih menu: ")

		// BACA MENU
		scanner.Scan()
		pilihan := scanner.Text()

		if pilihan == "1" {
			lihatTugas()

		} else if pilihan == "2" {
			fmt.Print("Tulis nama tugas: ")
			scanner.Scan()
			namaTugas := scanner.Text()
			tambahTugas(namaTugas)

		} else if pilihan == "3" {
			lihatTugas()
			fmt.Print("Masukkan ID tugas: ")
			scanner.Scan()
			inputID := scanner.Text()

			var id int
			fmt.Sscan(inputID, &id)
			tandaiSelesai(id)

		} else if pilihan == "4" {
			fmt.Println("Daaah!")
			break

		} else {
			fmt.Println("Pilihan salah.")
		}
	}
}

func lihatTugas() {
	fmt.Println("--- DAFTAR TUGAS ---")
	if len(daftarTugas) == 0 {
		fmt.Println("(Kosong)")
	}
	for i := 0; i < len(daftarTugas); i++ {
		t := daftarTugas[i]
		status := "[ ]"
		if t.Selesai {
			status = "[X]"
		}
		fmt.Printf("%d. %s %s\n", t.ID, status, t.Deskripsi)
	}
}

func tambahTugas(deskripsi string) {
	tugasBaru := Tugas{
		ID:        idCounter,
		Deskripsi: deskripsi,
		Selesai:   false,
	}
	daftarTugas = append(daftarTugas, tugasBaru)
	idCounter++
	fmt.Println("-> Tugas berhasil disimpan!")
}

func tandaiSelesai(id int) {
	ketemu := false
	for i := 0; i < len(daftarTugas); i++ {
		if daftarTugas[i].ID == id {
			daftarTugas[i].Selesai = true
			fmt.Println("-> Status diupdate jadi Selesai.")
			ketemu = true
			break
		}
	}
	if !ketemu {
		fmt.Println("-> ID tidak ditemukan.")
	}
}
