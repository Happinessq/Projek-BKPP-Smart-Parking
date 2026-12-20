package main

import "fmt"

func main() {
	var kapasitasMax, terisi, sisaSlot, pilihan int
	var jumlahKendaraan, durasi, biaya, totalPendapatan int
	var rataPendapatan float64
	var platNomor, jenis string
	var isMember bool

	kapasitasMax = 20
	terisi = 0
	totalPendapatan = 0
	pilihan = 0

	// WHILE LOOP di Golang ditulis menggunakan 'for kondisi'
	for pilihan != 4 {
		sisaSlot = kapasitasMax - terisi
		fmt.Println("\n=== SMART PARKING SYSTEM ===")
		fmt.Println("Slot Tersedia:", sisaSlot, "/", kapasitasMax)
		fmt.Println("1. Kendaraan Masuk")
		fmt.Println("2. Kendaraan Keluar & Bayar")
		fmt.Println("3. Laporan Pendapatan")
		fmt.Println("4. Keluar Program")
		fmt.Print("Pilih menu: ")
		fmt.Scan(&pilihan)

		if pilihan == 1 {
			fmt.Print("Jumlah kendaraan masuk: ")
			fmt.Scan(&jumlahKendaraan)

			// FOR LOOP untuk memproses sejumlah kendaraan
			for i := 1; i <= jumlahKendaraan; i++ {
				if terisi < kapasitasMax {
					fmt.Print("Plat nomor: ")
					fmt.Scan(&platNomor)
					fmt.Print("Jenis (Motor/Mobil): ")
					fmt.Scan(&jenis)

					terisi++
					fmt.Println("Berhasil masuk:", platNomor, "-", jenis)
				} else {
					fmt.Println("Parkiran penuh, kendaraan ke-", i, "ditolak")
				}
			}

		} else if pilihan == 2 {
			// NESTED-IF berlapis sesuai input
			if terisi > 0 {
				fmt.Print("Plat nomor keluar: ")
				fmt.Scan(&platNomor)
				fmt.Print("Jenis (Motor/Mobil): ")
				fmt.Scan(&jenis)
				fmt.Print("Durasi parkir (jam): ")
				fmt.Scan(&durasi)
				fmt.Print("Member (true/false): ")
				fmt.Scan(&isMember)

				if jenis == "Motor" {
					biaya = durasi * 2000
				} else if jenis == "Mobil" {
					biaya = durasi * 5000
				} else {
					biaya = durasi * 3000
				}

				if isMember {
					biaya = biaya - ((biaya * 20) / 100)
				}

				terisi--
				totalPendapatan = totalPendapatan + biaya
				fmt.Println("Plat:", platNomor, "| Total Bayar: Rp", biaya)
			} else {
				fmt.Println("Area parkir masih kosong")
			}

		} else if pilihan == 3 {
			fmt.Println("Total Pendapatan: Rp", totalPendapatan)
			if totalPendapatan > 0 {
				rataPendapatan = float64(totalPendapatan) / float64(kapasitasMax)
				fmt.Println("Rata-rata per slot kapasitas: Rp", rataPendapatan)
			}

		} else if pilihan != 4 {
			fmt.Println("Pilihan menu tidak valid")
		}
	}

	fmt.Println("Sistem dimatikan.")
}
