package main

import (
	"fmt"
	"time"
)

type MataKuliah struct {
	kode, nama, dosen, hari, mulai, selesai, ruang string
}

var jadwal []MataKuliah

func main() {
	for {
		fmt.Println("\n========== JADWALKU ==========")
		fmt.Println("1. Tambah jadwal")
		fmt.Println("2. Lihat jadwal")
		fmt.Println("3. Ubah jadwal")
		fmt.Println("4. Hapus jadwal")
		fmt.Println("5. Cari (sequential)")
		fmt.Println("6. Cari (binary)")
		fmt.Println("7. Urut (selection)")
		fmt.Println("8. Urut (insertion)")
		fmt.Println("9. Statistik")
		fmt.Println("0. Keluar")
		fmt.Print("Pilih: ")

		var pilih string
		fmt.Scan(&pilih)

		if pilih == "1" {
			tambah()
			time.Sleep(1 * time.Second)
		} else if pilih == "2" {
			lihat()
			time.Sleep(3 * time.Second)
		} else if pilih == "3" {
			ubah()
			time.Sleep(1 * time.Second)
		} else if pilih == "4" {
			hapus()
			time.Sleep(1 * time.Second)
		} else if pilih == "5" {
			cariSequential()
			time.Sleep(2 * time.Second)
		} else if pilih == "6" {
			cariBinary()
			time.Sleep(2 * time.Second)
		} else if pilih == "7" {
			selectionSort()
			fmt.Println("Sudah diurutkan berdasarkan hari dan jam")
			time.Sleep(1 * time.Second)
		} else if pilih == "8" {
			insertionSort()
			fmt.Println("Sudah diurutkan berdasarkan hari dan jam")
			time.Sleep(1 * time.Second)
		} else if pilih == "9" {
			statistik()
			time.Sleep(3 * time.Second)
		} else if pilih == "0" {
			fmt.Println("Program berhenti")
			time.Sleep(1 * time.Second)
			fmt.Println("sampai jumpa lagi")
			time.Sleep(1 * time.Second)
			break
		} else {
			fmt.Println("Pilihan salah")
			time.Sleep(1 * time.Second)
		}
	}
}

func tambah() {
	var mk MataKuliah

	fmt.Print("Kode Matkul: ")
	fmt.Scan(&mk.kode)

	if mk.kode == "" {
		fmt.Println("Kode Matkul tidak boleh kosong")
		return
	}

	for _, j := range jadwal {
		if j.kode == mk.kode {
			fmt.Print("Nama Matkul: ")
			fmt.Scan(&mk.nama)

			if mk.nama == "" {
				fmt.Println("Nama Matkul tidak boleh kosong")
				return
			}

			if j.nama != mk.nama {
				fmt.Printf("Kode %s sudah dipakai untuk mata kuliah %s, silakan cari kode lain\n", mk.kode, j.nama)
				return
			}

			fmt.Printf("Kode %s untuk mata kuliah %s (tambah pertemuan)\n", mk.kode, mk.nama)
			break
		}
	}

	kodeSudahAda := false
	for _, j := range jadwal {
		if j.kode == mk.kode {
			kodeSudahAda = true
			break
		}
	}

	if !kodeSudahAda {
		fmt.Print("Nama Matkul: ")
		fmt.Scan(&mk.nama)

		if mk.nama == "" {
			fmt.Println("Nama Matkul tidak boleh kosong")
			return
		}
	}

	fmt.Print("Dosen: ")
	fmt.Scan(&mk.dosen)
	fmt.Print("Hari: ")
	fmt.Scan(&mk.hari)
	fmt.Print("Jam mulai (HH:MM): ")
	fmt.Scan(&mk.mulai)
	fmt.Print("Jam selesai (HH:MM): ")
	fmt.Scan(&mk.selesai)
	fmt.Print("Ruangan: ")
	fmt.Scan(&mk.ruang)

	if cekBentrok(mk, -1) {
		fmt.Println("Jadwal bentrok")
		return
	}

	jadwal = append(jadwal, mk)
	fmt.Println("Berhasil ditambah")
}

func lihat() {
	if len(jadwal) == 0 {
		fmt.Println("Kosong, belum ada jadwal")
		return
	}
	fmt.Println("\n--- DAFTAR JADWAL ---")
	fmt.Println("============================================================================================")
	fmt.Printf("%-8s %-30s %-20s %-10s %-13s %-10s\n",
		"Kode", "Mata Kuliah", "Dosen", "Hari", "Jam", "Ruangan")
	fmt.Println("============================================================================================")

	for _, j := range jadwal {
		fmt.Printf("%-8s %-30s %-20s %-10s %-13s %-10s\n",
			j.kode,
			j.nama,
			j.dosen,
			j.hari,
			j.mulai+"-"+j.selesai,
			j.ruang)
	}
	fmt.Println("============================================================================================")
	fmt.Printf("Total: %d jadwal\n", len(jadwal))
}

func ubah() {
	if len(jadwal) == 0 {
		fmt.Println("Kosong, belum ada jadwal")
		return
	}

	var kode string
	fmt.Print("Masukkan kode Matkul yang akan diubah: ")
	fmt.Scan(&kode)

	for i, j := range jadwal {
		if j.kode == kode {
			fmt.Println("Data lama:", j.nama, j.dosen)

			var mkBaru = j
			fmt.Print("Nama baru: ")
			fmt.Scan(&mkBaru.nama)
			fmt.Print("Dosen baru: ")
			fmt.Scan(&mkBaru.dosen)
			fmt.Print("Hari baru: ")
			fmt.Scan(&mkBaru.hari)
			fmt.Print("Jam mulai baru (HH:MM): ")
			fmt.Scan(&mkBaru.mulai)
			fmt.Print("Jam selesai baru (HH:MM): ")
			fmt.Scan(&mkBaru.selesai)
			fmt.Print("Ruangan baru: ")
			fmt.Scan(&mkBaru.ruang)

			for i2, j2 := range jadwal {
				if i2 != i && j2.kode == mkBaru.kode && j2.nama != mkBaru.nama {
					fmt.Printf("Kode %s sudah dipakai untuk mata kuliah %s\n", mkBaru.kode, j2.nama)
					return
				}
			}

			if cekBentrok(mkBaru, i) {
				fmt.Println("Jadwal bentrok")
				return
			}

			jadwal[i] = mkBaru
			fmt.Println("Berhasil diubah")
			return
		}
	}
	fmt.Println("Kode tidak ditemukan")
}

func hapus() {
	if len(jadwal) == 0 {
		fmt.Println("Kosong, belum ada jadwal")
		return
	}

	var kode string
	fmt.Print("Masukkan kode Matkul yang akan dihapus: ")
	fmt.Scan(&kode)

	for i, j := range jadwal {
		if j.kode == kode {
			jadwal = append(jadwal[:i], jadwal[i+1:]...)
			fmt.Println("Berhasil dihapus")
			return
		}
	}
	fmt.Println("Kode tidak ditemukan")
}

func cariSequential() {
	if len(jadwal) == 0 {
		fmt.Println("Kosong, belum ada jadwal")
		return
	}

	fmt.Println("\nCari berdasarkan:")
	fmt.Println("1. Hari")
	fmt.Println("2. Kode MK")
	fmt.Println("3. Dosen")
	fmt.Println("4. Nama MK")
	fmt.Print("Pilih: ")

	var pilih string
	fmt.Scan(&pilih)

	var cari string
	var ketemu bool

	if pilih == "1" {
		fmt.Print("Hari (Senin/Selasa/Rabu/Kamis/Jumat/Sabtu/Minggu): ")
		fmt.Scan(&cari)
		for _, j := range jadwal {
			if j.hari == cari {
				fmt.Printf("  %s - %s (%s) %s-%s, %s\n", j.kode, j.nama, j.dosen, j.mulai, j.selesai, j.ruang)
				ketemu = true
			}
		}
	} else if pilih == "2" {
		fmt.Print("Masukkan kode MK: ")
		fmt.Scan(&cari)
		for _, j := range jadwal {
			if j.kode == cari {
				fmt.Printf("  %s - %s (%s) %s-%s, %s\n", j.kode, j.nama, j.dosen, j.mulai, j.selesai, j.ruang)
				ketemu = true
			}
		}
	} else if pilih == "3" {
		fmt.Print("Masukkan nama dosen: ")
		fmt.Scan(&cari)
		for _, j := range jadwal {
			if j.dosen == cari {
				fmt.Printf("  %s - %s (%s) %s-%s, %s\n", j.kode, j.nama, j.dosen, j.mulai, j.selesai, j.ruang)
				ketemu = true
			}
		}
	} else if pilih == "4" {
		fmt.Print("Masukkan nama MK: ")
		fmt.Scan(&cari)
		for _, j := range jadwal {
			if j.nama == cari {
				fmt.Printf("  %s - %s (%s) %s-%s, %s\n", j.kode, j.nama, j.dosen, j.mulai, j.selesai, j.ruang)
				ketemu = true
			}
		}
	} else {
		fmt.Println("Pilihan salah")
		return
	}

	if !ketemu {
		fmt.Println("Tidak ditemukan")
	}
}

func cariBinary() {
	if len(jadwal) == 0 {
		fmt.Println("Kosong")
		return
	}

	temp := make([]MataKuliah, len(jadwal))
	copy(temp, jadwal)

	for i := 0; i < len(temp)-1; i++ {
		for j := i + 1; j < len(temp); j++ {
			if temp[i].nama > temp[j].nama {
				temp[i], temp[j] = temp[j], temp[i]
			}
		}
	}

	fmt.Println("\nCari berdasarkan:")
	fmt.Println("1. Nama MK (harus persis)")
	fmt.Println("2. Kode MK")
	fmt.Print("Pilih: ")

	var pilih string
	fmt.Scan(&pilih)

	var cari string
	var ketemu bool

	if pilih == "1" {
		fmt.Print("Masukkan nama MK: ")
		fmt.Scan(&cari)

		kiri, kanan := 0, len(temp)-1
		for kiri <= kanan {
			tengah := (kiri + kanan) / 2
			if temp[tengah].nama == cari {
				fmt.Printf("Ketemu: %s - %s, %s %s-%s, %s\n", temp[tengah].kode, temp[tengah].nama, temp[tengah].hari, temp[tengah].mulai, temp[tengah].selesai, temp[tengah].ruang)
				ketemu = true
				break
			} else if temp[tengah].nama < cari {
				kiri = tengah + 1
			} else {
				kanan = tengah - 1
			}
		}
	} else if pilih == "2" {
		fmt.Print("Masukkan kode MK: ")
		fmt.Scan(&cari)
		for _, j := range jadwal {
			if j.kode == cari {
				fmt.Printf("Ketemu: %s - %s, %s %s-%s, %s\n", j.kode, j.nama, j.hari, j.mulai, j.selesai, j.ruang)
				ketemu = true
			}
		}
	} else {
		fmt.Println("Pilihan salah")
		return
	}

	if !ketemu {
		fmt.Println("Tidak ditemukan")
	}
}

func jamKeMenit(jam string) int {
	var j, m int
	fmt.Sscanf(jam, "%d:%d", &j, &m)
	return j*60 + m
}

func hariKeAngka(hari string) int {
	switch hari {
	case "Senin":
		return 1
	case "Selasa":
		return 2
	case "Rabu":
		return 3
	case "Kamis":
		return 4
	case "Jumat":
		return 5
	case "Sabtu":
		return 6
	case "Minggu":
		return 7
	default:
		return 99
	}
}

func totalMenit(hari string, jam string) int {
	return hariKeAngka(hari)*1000 + jamKeMenit(jam)
}

func selectionSort() {
	for i := 0; i < len(jadwal)-1; i++ {
		min := i
		for j := i + 1; j < len(jadwal); j++ {
			if totalMenit(jadwal[j].hari, jadwal[j].mulai) < totalMenit(jadwal[min].hari, jadwal[min].mulai) {
				min = j
			}
		}
		jadwal[i], jadwal[min] = jadwal[min], jadwal[i]
	}
}

func insertionSort() {
	for i := 1; i < len(jadwal); i++ {
		key := jadwal[i]
		j := i - 1
		for j >= 0 && totalMenit(jadwal[j].hari, jadwal[j].mulai) > totalMenit(key.hari, key.mulai) {
			jadwal[j+1] = jadwal[j]
			j--
		}
		jadwal[j+1] = key
	}
}

func statistik() {
	if len(jadwal) == 0 {
		fmt.Println("Kosong, belum ada jadwal")
		return
	}

	totalJam := 0
	dosenMap := make(map[string]int)
	kelasMap := make(map[string]int)

	for _, j := range jadwal {
		jam := jamKeMenit(j.selesai) - jamKeMenit(j.mulai)
		totalJam += jam

		dosenMap[j.dosen] += jam
		kelasMap[j.kode] += jam
	}

	fmt.Println("\n--- STATISTIK ---")
	fmt.Printf("Total jam kuliah per minggu: %.2f jam\n", float64(totalJam)/60)

	fmt.Println("\nTotal jam per dosen:")
	for dosen, jam := range dosenMap {
		fmt.Printf("  %s: %.2f jam\n", dosen, float64(jam)/60)
	}

	fmt.Println("\nTotal jam per mata kuliah:")
	for kode, jam := range kelasMap {
		fmt.Printf("  %s: %.2f jam\n", kode, float64(jam)/60)
	}

	fmt.Printf("\nTotal MK terdaftar: %d\n", len(jadwal))
}

func cekBentrok(mk MataKuliah, idx int) bool {
	mulaiBaru := jamKeMenit(mk.mulai)
	selesaiBaru := jamKeMenit(mk.selesai)

	for i, j := range jadwal {
		if i == idx {
			continue
		}
		if j.hari != mk.hari {
			continue
		}

		mulaiLama := jamKeMenit(j.mulai)
		selesaiLama := jamKeMenit(j.selesai)

		if mulaiBaru < selesaiLama && selesaiBaru > mulaiLama {
			if j.ruang == mk.ruang {
				fmt.Printf("Bentrok ruangan %s dengan jadwal %s (ruang %s)\n", mk.nama, j.nama, j.ruang)
				return true
			}
			if j.dosen == mk.dosen {
				fmt.Printf("Bentrok dosen %s dengan jadwal %s\n", mk.nama, j.nama)
				return true
			}
		}
	}
	return false
}