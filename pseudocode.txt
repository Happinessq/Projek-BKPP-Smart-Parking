program SmartParkingSystem
kamus
    kapasitasMax, terisi, sisaSlot, pilihan : integer
    jumlahKendaraan, i, durasi, biaya, totalPendapatan : integer
    rataPendapatan : real
    platNomor, jenis : string
    isMember : boolean
algoritma
    kapasitasMax = 20
    terisi = 0
    totalPendapatan = 0
    pilihan = 0

    // WHILE LOOP: Perulangan menu utama hingga user memilih 4 (Keluar)
    while pilihan != 4 do
        sisaSlot = kapasitasMax - terisi
        output("=== SMART PARKING SYSTEM ===")
        output("Slot Tersedia: ", sisaSlot, " / ", kapasitasMax)
        output("1. Kendaraan Masuk")
        output("2. Kendaraan Keluar & Bayar")
        output("3. Laporan Pendapatan")
        output("4. Keluar Program")
        input(pilihan)

        if pilihan == 1 then
            input(jumlahKendaraan)
            
            // FOR LOOP: Memproses input sebanyak jumlahKendaraan yang datang
            for i = 1 to jumlahKendaraan do
                if terisi < kapasitasMax then
                    input(platNomor)
                    input(jenis)
                    terisi = terisi + 1
                    output("Berhasil masuk: ", platNomor, " (", jenis, ")")
                else
                    output("Parkiran penuh, kendaraan ditolak")
                endif
            endfor

        else if pilihan == 2 then
            // NESTED-IF: Cek apakah ada kendaraan di dalam sebelum proses keluar
            if terisi > 0 then
                input(platNomor)
                input(jenis)
                input(durasi)
                input(isMember)

                if jenis == "Motor" then
                    biaya = durasi * 2000
                else if jenis == "Mobil" then
                    biaya = durasi * 5000
                else
                    biaya = durasi * 3000
                endif

                // Diskon 20% khusus member (dibulatkan pakai div)
                if isMember then
                    biaya = biaya - ((biaya * 20) div 100)
                endif

                terisi = terisi - 1
                totalPendapatan = totalPendapatan + biaya
                output("Plat: ", platNomor, " | Total Bayar: Rp", biaya)
            else
                output("Area parkir masih kosong")
            endif

        else if pilihan == 3 then
            output("Total Pendapatan: Rp", totalPendapatan)
            if totalPendapatan > 0 then
                rataPendapatan = totalPendapatan / kapasitasMax
                output("Rata-rata per slot kapasitas: Rp", rataPendapatan)
            endif

        else if pilihan != 4 then
            output("Pilihan menu tidak valid")
        endif
    endwhile

    output("Sistem dimatikan.")
endprogram
