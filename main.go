package main

import "fmt"

func main() {
	// Tipe data dasar: string, int, float64, bool
	var ulang string
	var namaPelanggan, idPelanggan, statusSubsidi string
	var golongan, meterAwal, meterAkhir, volume, hariTerlambat int
	var biayaAir, biayaAdmin, nominalSubsidi, nominalDenda, totalTagihan float64
	var adaSubsidi, inputValid bool

	// Variabel rekapitulasi
	var jumlahTransaksi int
	var totalVolumeSemua int
	var totalPendapatanSemua float64

	fmt.Println("================================================================")
	fmt.Println("     APLIKASI PENGELOLAAN PEMAKAIAN AIR BERSIH & TAGIHAN        ")
	fmt.Println("                (Sistem Tarif Progresif PDAM)                   ")
	fmt.Println("================================================================")

	// [WHILE-STYLE LOOP] Perulangan utama selama user menjawab y/Y
	ulang = "y"
	for ulang == "y" || ulang == "Y" {
		fmt.Println("\n--- INPUT DATA PELANGGAN ---")
		fmt.Print("ID Pelanggan (tanpa spasi)   : ")
		fmt.Scan(&idPelanggan)

		fmt.Print("Nama Pelanggan (1 kata)      : ")
		fmt.Scan(&namaPelanggan)

		// 1. [WHILE-STYLE LOOP] Validasi Input Golongan Pelanggan
		inputValid = false
		for !inputValid {
			fmt.Println("\nPilih Golongan Pelanggan:")
			fmt.Println("1. Sosial / Umum      (Admin: Rp 5.000)")
			fmt.Println("2. Rumah Tangga       (Admin: Rp 10.000)")
			fmt.Println("3. Niaga / Komersial  (Admin: Rp 20.000)")
			fmt.Println("4. Industri           (Admin: Rp 35.000)")
			fmt.Print("Masukkan pilihan (1-4)       : ")
			fmt.Scan(&golongan)

			if golongan >= 1 && golongan <= 4 {
				inputValid = true
			} else {
				fmt.Println("[ERROR] Golongan tidak valid! Silakan masukkan angka 1 sampai 4.")
			}
		}

		// 2. [WHILE-STYLE LOOP] Validasi Meter Awal & Meter Akhir
		inputValid = false
		for !inputValid {
			fmt.Print("\nAngka Meter Awal (m3)        : ")
			fmt.Scan(&meterAwal)
			if meterAwal < 0 {
				fmt.Println("[ERROR] Meter awal tidak boleh bernilai negatif!")
				continue
			}

			fmt.Print("Angka Meter Akhir (m3)       : ")
			fmt.Scan(&meterAkhir)
			if meterAkhir < meterAwal {
				fmt.Println("[ERROR] Meter akhir tidak boleh lebih kecil dari meter awal!")
			} else {
				inputValid = true
			}
		}

		volume = meterAkhir - meterAwal

		// 3. [WHILE-STYLE LOOP] Validasi Status Subsidi
		inputValid = false
		for !inputValid {
			fmt.Print("\nApakah pelanggan penerima subsidi? (y/n): ")
			fmt.Scan(&statusSubsidi)
			if statusSubsidi == "y" || statusSubsidi == "Y" {
				adaSubsidi = true
				inputValid = true
			} else if statusSubsidi == "n" || statusSubsidi == "N" {
				adaSubsidi = false
				inputValid = true
			} else {
				fmt.Println("[ERROR] Input tidak valid! Masukkan 'y' atau 'n'.")
			}
		}

		// 4. [WHILE-STYLE LOOP] Validasi Hari Keterlambatan
		inputValid = false
		for !inputValid {
			fmt.Print("Jumlah hari keterlambatan bayar (0 jika tepat waktu): ")
			fmt.Scan(&hariTerlambat)
			if hariTerlambat < 0 {
				fmt.Println("[ERROR] Hari keterlambatan tidak boleh negatif!")
			} else {
				inputValid = true
			}
		}

		// 5. Perhitungan Tarif Progresif (Bertingkat) berdasarkan Golongan
		var namaGolongan string
		var tarifBlok [4]float64
		labelBlok := [4]string{
			"Blok 1 ( 0-10 m3)",
			"Blok 2 (11-20 m3)",
			"Blok 3 (21-30 m3)",
			"Blok 4 ( > 30 m3)",
		}

		switch golongan {
		case 1:
			namaGolongan = "Sosial / Umum"
			tarifBlok = [4]float64{1500, 2000, 2500, 3000}
			biayaAdmin = 5000
		case 2:
			namaGolongan = "Rumah Tangga"
			tarifBlok = [4]float64{2500, 3500, 4500, 6000}
			biayaAdmin = 10000
		case 3:
			namaGolongan = "Niaga / Komersial"
			tarifBlok = [4]float64{4500, 6000, 7500, 9500}
			biayaAdmin = 20000
		case 4:
			namaGolongan = "Industri"
			tarifBlok = [4]float64{6500, 8500, 10500, 13000}
			biayaAdmin = 35000
		}

		// [FOR LOOP KLASIK] Menghitung pemakaian & biaya tiap blok secara bertingkat
		var pakaiBlok [4]int
		var biayaBlok [4]float64
		biayaAir = 0
		sisa := volume

		for i := 0; i < 4; i++ {
			if sisa <= 0 {
				break
			}
			if i < 3 && sisa > 10 {
				pakaiBlok[i] = 10
				sisa -= 10
			} else {
				pakaiBlok[i] = sisa
				sisa = 0
			}
			biayaBlok[i] = float64(pakaiBlok[i]) * tarifBlok[i]
			biayaAir += biayaBlok[i]
		}

		// 6. Perhitungan Subsidi
		nominalSubsidi = 0
		if adaSubsidi {
			if golongan == 1 || golongan == 2 {
				nominalSubsidi = biayaAir * 0.25
			} else if golongan == 3 {
				nominalSubsidi = biayaAir * 0.10
			} else {
				fmt.Println("\n[INFO] Golongan Industri tidak berhak menerima subsidi.")
				nominalSubsidi = 0
			}
		}

		// 7. Perhitungan Denda Keterlambatan
		nominalDenda = 0
		if hariTerlambat > 0 {
			nominalDenda = float64(hariTerlambat) * 2000
			if nominalDenda > 100000 {
				nominalDenda = 100000
			}
			if hariTerlambat > 30 {
				nominalDenda = nominalDenda + 25000
			}
		}

		// 8. Total Tagihan Akhir
		totalTagihan = biayaAir - nominalSubsidi + biayaAdmin + nominalDenda
		if totalTagihan < 0 {
			totalTagihan = 0
		}

		// Update rekapitulasi harian
		jumlahTransaksi++
		totalVolumeSemua += volume
		totalPendapatanSemua += totalTagihan

		// 9. Tampilkan Struk / Rincian Tagihan
		fmt.Println("\n================================================================")
		fmt.Println("                     RINCIAN TAGIHAN AIR                        ")
		fmt.Println("================================================================")
		fmt.Printf("ID / Nama Pelanggan  : %s / %s\n", idPelanggan, namaPelanggan)
		fmt.Printf("Golongan             : %s\n", namaGolongan)
		fmt.Printf("Meter Awal - Akhir   : %d m3 - %d m3\n", meterAwal, meterAkhir)
		fmt.Printf("Total Pemakaian      : %d m3\n", volume)
		fmt.Println("----------------------------------------------------------------")
		fmt.Println("Rincian Tarif Progresif:")
		// [FOR LOOP KLASIK] Cetak rincian blok yang terpakai
		for i := 0; i < 4; i++ {
			if pakaiBlok[i] > 0 {
				fmt.Printf("  %s  : %2d m3 x Rp %7.0f = Rp %10.0f\n", labelBlok[i], pakaiBlok[i], tarifBlok[i], biayaBlok[i])
			}
		}
		fmt.Println("----------------------------------------------------------------")
		fmt.Printf("Subtotal Biaya Air   : Rp %10.0f\n", biayaAir)
		fmt.Printf("Potongan Subsidi     : Rp %10.0f (-)\n", nominalSubsidi)
		fmt.Printf("Biaya Administrasi   : Rp %10.0f (+)\n", biayaAdmin)
		fmt.Printf("Denda Keterlambatan  : Rp %10.0f (+) [%d hari]\n", nominalDenda, hariTerlambat)
		fmt.Println("================================================================")
		fmt.Printf("TOTAL TAGIHAN        : Rp %10.0f\n", totalTagihan)
		fmt.Println("================================================================")

		// [WHILE-STYLE LOOP] Tanya apakah ingin menghitung pelanggan lain
		inputValid = false
		for !inputValid {
			fmt.Print("\nHitung tagihan pelanggan lain? (y/n): ")
			fmt.Scan(&ulang)
			if ulang == "y" || ulang == "Y" || ulang == "n" || ulang == "N" {
				inputValid = true
			} else {
				fmt.Println("[ERROR] Masukkan 'y' untuk ya atau 'n' untuk keluar.")
			}
		}
	}

	// Rekapitulasi akhir sebelum program ditutup
	fmt.Println("\n================================================================")
	fmt.Println("                  REKAPITULASI TRANSAKSI HARI INI               ")
	fmt.Println("================================================================")
	fmt.Printf("Jumlah Pelanggan Diproses : %d pelanggan\n", jumlahTransaksi)
	fmt.Printf("Total Volume Pemakaian    : %d m3\n", totalVolumeSemua)
	fmt.Printf("Total Pendapatan Tagihan  : Rp %.0f\n", totalPendapatanSemua)
	fmt.Println("================================================================")
	fmt.Println("Terima kasih telah menggunakan aplikasi ini!")
}