package main

import "fmt"

func main() {
	// Kapasitas maksimal & sisa slot awal (int)
	const maxMotor int = 10
	const maxMobil int = 5
	var slotMotor int = maxMotor
	var slotMobil int = maxMobil

	var menu, jenis, jam, totalKeluar int
	var tarif, uangBayar, kembalian, totalPendapatan float64
	var namaKategori, konfirmasi string
	var valid bool
	var jalan bool = true

	for jalan {
		fmt.Println("\n======================================")
		fmt.Println("      SISTEM PARKIR SEDERHANA         ")
		fmt.Println("======================================")
		fmt.Printf("Sisa Slot -> Motor: %d | Mobil: %d\n", slotMotor, slotMobil)
		fmt.Println("--------------------------------------")
		fmt.Println("1. Kendaraan Masuk")
		fmt.Println("2. Kendaraan Keluar & Bayar")
		fmt.Println("3. Tutup Shift (Keluar Program)")
		fmt.Println("======================================")
		fmt.Print("Pilih menu (1-3): ")
		fmt.Scan(&menu)

		if menu == 1 {
			// Validasi pilihan jenis kendaraan
			valid = false
			for !valid {
				fmt.Print("Jenis Kendaraan (1.Motor / 2.Mobil): ")
				fmt.Scan(&jenis)
				if jenis == 1 || jenis == 2 {
					valid = true
				} else {
					fmt.Println("[ERROR] Pilihan tidak valid! Masukkan 1 atau 2.")
				}
			}

			// Cek ketersediaan slot
			if jenis == 1 && slotMotor > 0 {
				slotMotor--
				fmt.Printf("[BERHASIL] 1 Motor masuk. Sisa slot motor: %d\n", slotMotor)
			} else if jenis == 2 && slotMobil > 0 {
				slotMobil--
				fmt.Printf("[BERHASIL] 1 Mobil masuk. Sisa slot mobil: %d\n", slotMobil)
			} else {
				fmt.Println("[MAAF] Slot parkir untuk kategori tersebut sudah PENUH!")
			}

		} else if menu == 2 {
			// Validasi jenis kendaraan keluar
			valid = false
			for !valid {
				fmt.Print("Jenis Kendaraan Keluar (1.Motor / 2.Mobil): ")
				fmt.Scan(&jenis)
				if jenis == 1 || jenis == 2 {
					valid = true
				} else {
					fmt.Println("[ERROR] Pilihan tidak valid! Masukkan 1 atau 2.")
				}
			}

			// Cek apakah memang ada kendaraan yang sedang parkir
			if (jenis == 1 && slotMotor == maxMotor) || (jenis == 2 && slotMobil == maxMobil) {
				fmt.Println("[ERROR] Tidak ada kendaraan kategori tersebut di dalam parkiran!")
			} else {
				// Validasi lama parkir (minimal 1 jam)
				valid = false
				for !valid {
					fmt.Print("Lama Parkir (dalam jam, minimal 1): ")
					fmt.Scan(&jam)
					if jam >= 1 {
						valid = true
					} else {
						fmt.Println("[ERROR] Lama parkir minimal 1 jam!")
					}
				}

				// Hitung tarif & kembalikan slot parkir
				if jenis == 1 {
					namaKategori = "Motor"
					tarif = float64(jam * 2000)
					slotMotor++
				} else {
					namaKategori = "Mobil"
					tarif = float64(jam * 5000)
					slotMobil++
				}

				// Validasi nominal uang pembayaran
				valid = false
				for !valid {
					fmt.Printf("Total Tagihan (%s): Rp %.0f | Uang Bayar: Rp ", namaKategori, tarif)
					fmt.Scan(&uangBayar)
					if uangBayar >= tarif {
						valid = true
					} else {
						fmt.Println("[ERROR] Uang pembayaran kurang!")
					}
				}

				kembalian = uangBayar - tarif
				totalPendapatan += tarif
				totalKeluar++

				// Cetak struk singkat
				fmt.Println("--------------------------------------")
				fmt.Printf("STRUK PARKIR | %s (%d jam)\n", namaKategori, jam)
				fmt.Printf("Total Bayar : Rp %.0f\n", tarif)
				fmt.Printf("Uang Bayar  : Rp %.0f\n", uangBayar)
				fmt.Printf("Kembalian   : Rp %.0f\n", kembalian)
				fmt.Println("--------------------------------------")
			}

		} else if menu == 3 {
			fmt.Print("Yakin ingin menutup shift? (y/n): ")
			fmt.Scan(&konfirmasi)
			if konfirmasi == "y" || konfirmasi == "Y" {
				jalan = false
				fmt.Println("\n======================================")
				fmt.Println("            SHIFT DITUTUP             ")
				fmt.Printf("Total Kendaraan Keluar : %d\n", totalKeluar)
				fmt.Printf("Total Pendapatan       : Rp %.0f\n", totalPendapatan)
				fmt.Println("======================================")
			}
		} else {
			fmt.Println("[ERROR] Menu tidak valid! Pilih angka 1, 2, atau 3.")
		}
	}
}
