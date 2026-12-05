package main

import "fmt"

// struct untuk menyimpan barang belanjaan
type Item struct {
	Nama   string
	Harga  float64
	Jumlah int
}

// 1. Fungsi manual mengubah huruf kapital menjadi huruf kecil (pengganti strings.ToLower)
func keHurufKecil(teks string) string {
	hasil := ""
	for i := 0; i < len(teks); i++ {
		karakter := teks[i]
		// Cek tabel ASCII: 'A' (65) sampai 'Z' (90)
		if karakter >= 'A' && karakter <= 'Z' {
			karakter = karakter + 32
		}
		hasil += string(karakter)
	}
	return hasil
}

// 2. Fungsi manual mengubah huruf kecil menjadi huruf kapital (pengganti strings.ToUpper)
func keHurufBesar(teks string) string {
	hasil := ""
	for i := 0; i < len(teks); i++ {
		karakter := teks[i]
		// Cek tabel ASCII: 'a' (97) sampai 'z' (122)
		if karakter >= 'a' && karakter <= 'z' {
			karakter = karakter - 32
		}
		hasil += string(karakter)
	}
	return hasil
}

// 3. Fungsi manual konversi string ke float64 & validasi angka (pengganti strconv.ParseFloat)
func stringKeFloat(teks string) (float64, bool) {
	if len(teks) == 0 {
		return 0, false
	}

	var hasil float64 = 0
	var pembagiDesimal float64 = 1
	var sudahTitik bool = false
	var adaDigit bool = false

	for i := 0; i < len(teks); i++ {
		c := teks[i]
		if c == '.' {
			// Tidak boleh ada lebih dari satu titik desimal
			if sudahTitik {
				return 0, false
			}
			sudahTitik = true
		} else if c >= '0' && c <= '9' {
			adaDigit = true
			digit := float64(c - '0')
			if !sudahTitik {
				hasil = hasil*10 + digit
			} else {
				pembagiDesimal *= 10
				hasil = hasil + (digit / pembagiDesimal)
			}
		} else {
			// Menangkap huruf, simbol, atau tanda minus '-'
			return 0, false
		}
	}

	return hasil, adaDigit
}

// 4. Fungsi manual konversi string ke int & validasi bilangan bulat (pengganti strconv.Atoi)
func stringKeInt(teks string) (int, bool) {
	if len(teks) == 0 {
		return 0, false
	}

	var hasil int = 0
	for i := 0; i < len(teks); i++ {
		c := teks[i]
		if c >= '0' && c <= '9' {
			digit := int(c - '0')
			hasil = hasil*10 + digit
		} else {
			// Menolak titik desimal, huruf, maupun tanda negatif '-'
			return 0, false
		}
	}
	return hasil, true
}

// 5. Fungsi manual format mata uang Rupiah dengan titik (pengganti strings.Join)
func formatRupiah(angka float64) string {
	nilaiBulat := int(angka)
	if nilaiBulat == 0 {
		return "Rp 0"
	}

	// Ubah integer menjadi string digit per digit
	strAngka := ""
	temp := nilaiBulat
	for temp > 0 {
		sisa := temp % 10
		strAngka = string(rune('0'+sisa)) + strAngka
		temp = temp / 10
	}

	// Sisipkan titik setiap 3 digit dari belakang
	hasil := ""
	hitungDigit := 0
	for i := len(strAngka) - 1; i >= 0; i-- {
		hasil = string(strAngka[i]) + hasil
		hitungDigit++
		if hitungDigit%3 == 0 && i != 0 {
			hasil = "." + hasil
		}
	}
	return "Rp " + hasil
}

// Validasi input float positif (> 0)
func inputFloatPositif(prompt string) float64 {
	var teks string
	for {
		fmt.Print(prompt)
		teks = ""
		fmt.Scanln(&teks)

		nilai, valid := stringKeFloat(teks)
		if !valid {
			fmt.Println("[ERROR] Input harus berupa angka positif yang valid (contoh: 15000)!")
			continue
		}
		if nilai <= 0 {
			fmt.Println("[ERROR] Nominal tidak boleh 0 atau negatif!")
			continue
		}
		return nilai
	}
}

// Validasi input integer positif (> 0)
func inputIntPositif(prompt string) int {
	var teks string
	for {
		fmt.Print(prompt)
		teks = ""
		fmt.Scanln(&teks)

		nilai, valid := stringKeInt(teks)
		if !valid {
			fmt.Println("[ERROR] Input harus berupa bilangan bulat positif (contoh: 2)!")
			continue
		}
		if nilai <= 0 {
			fmt.Println("[ERROR] Jumlah barang tidak boleh 0!")
			continue
		}
		return nilai
	}
}

// Validasi konfirmasi y atau n menggunakan percabangan switch
func inputKonfirmasi(prompt string) bool {
	var teks string
	for {
		fmt.Print(prompt)
		teks = ""
		fmt.Scanln(&teks)

		pilihan := keHurufKecil(teks)
		switch pilihan {
		case "y":
			return true
		case "n":
			return false
		default:
			fmt.Println("[ERROR] Pilihan tidak valid! Ketik 'y' untuk Ya atau 'n' untuk Tidak.")
		}
	}
}

// Penentuan persentase diskon bertingkat
func hitungPersenDiskon(subtotal float64) float64 {
	if subtotal >= 250000 {
		return 0.20 // Diskon 20%
	} else if subtotal >= 100000 {
		return 0.10 // Diskon 10%
	}
	return 0.0 // Diskon 0%
}

func main() {
	// Katalog barang menggunakan map
	katalogBarang := map[string]float64{
		"bakso-bakar":  10000,
		"mie-ayam":     25000,
		"es-teh-manis": 8000,
		"nasi-goreng":  35000,
		"ayam-geprek":  30000,
		"kopi-susu":    18000,
	}

	var keranjang []Item

	fmt.Println("==========================================")
	fmt.Println("       APLIKASI KASIR & SISTEM DISKON     ")
	fmt.Println("==========================================")
	fmt.Println("Katalog Tersedia (Gunakan tanda '-' untuk spasi):")
	fmt.Println("- Bakso-Bakar (Rp 10.000) | Mie-Ayam (Rp 25.000)")
	fmt.Println("- Nasi-Goreng (Rp 35.000) | Ayam-Geprek (Rp 30.000)")
	fmt.Println("- Es-Teh-Manis (Rp 8.000) | Kopi-Susu (Rp 18.000)")
	fmt.Println("*(Barang di luar katalog tetap bisa diinput manual)*")

	// Loop input barang belanjaan
	for {
		fmt.Println("\n--- Input Barang ---")
		var nama string
		for {
			fmt.Print("Nama Barang   : ")
			nama = ""
			fmt.Scanln(&nama)
			if nama != "" {
				break
			}
			fmt.Println("[ERROR] Nama barang tidak boleh kosong!")
		}

		// Cek apakah barang ada di katalog
		var harga float64
		hargaKatalog, ditemukan := katalogBarang[keHurufKecil(nama)]
		if ditemukan {
			harga = hargaKatalog
			fmt.Printf("Harga Satuan  : %s\n", formatRupiah(harga))
		} else {
			fmt.Println("[INFO] Barang tidak ada di katalog, silakan masukkan harga manual.")
			harga = inputFloatPositif("Harga Satuan  : Rp ")
		}

		jumlah := inputIntPositif("Jumlah Beli   : ")

		keranjang = append(keranjang, Item{
			Nama:   nama,
			Harga:  harga,
			Jumlah: jumlah,
		})

		if !inputKonfirmasi("Tambah barang lagi? (y/n): ") {
			break
		}
	}

	// Hitung subtotal dan diskon bertingkat
	var subtotal float64 = 0
	for i := 0; i < len(keranjang); i++ {
		subtotal += keranjang[i].Harga * float64(keranjang[i].Jumlah)
	}

	persenDiskon := hitungPersenDiskon(subtotal)
	nominalDiskon := subtotal * persenDiskon

	// Tampilkan ringkasan belanja & diskon
	fmt.Println("\n--- Ringkasan Belanja & Diskon Belanja ---")
	for i := 0; i < len(keranjang); i++ {
		totalItem := keranjang[i].Harga * float64(keranjang[i].Jumlah)
		fmt.Printf("%d. %s (%dx @ %s) = %s\n", i+1, keranjang[i].Nama, keranjang[i].Jumlah, formatRupiah(keranjang[i].Harga), formatRupiah(totalItem))
	}
	fmt.Println("-------------------------------------------")
	fmt.Printf("Subtotal Belanja : %s\n", formatRupiah(subtotal))
	if persenDiskon > 0 {
		fmt.Printf("Diskon Belanja   : %.0f%% (-%s)\n", persenDiskon*100, formatRupiah(nominalDiskon))
	} else {
		fmt.Println("Diskon Belanja   : 0% (Belanja minimal Rp 100.000 untuk diskon 10%)")
	}

	// Kode voucher promo menggunakan percabangan switch
	var diskonVoucher float64 = 0
	var kodeDipakai string = ""
	fmt.Println("\n--- Promo & Pembayaran ---")
	if inputKonfirmasi("Apakah pembeli memiliki kode voucher promo? (y/n): ") {
		var inputKode string
		var selesaiVoucher bool = false
		for !selesaiVoucher {
			fmt.Print("Masukkan Kode Voucher (BELANJASENIN / HEMAT) atau ketik 'BATAL': ")
			inputKode = ""
			fmt.Scanln(&inputKode)

			switch keHurufBesar(inputKode) {
			case "BELANJASENIN":
				diskonVoucher = subtotal * 0.05
				kodeDipakai = "BELANJASENIN (Ekstra 5%)"
				fmt.Println("[INFO] Voucher BELANJASENIN berhasil diterapkan!")
				selesaiVoucher = true
			case "HEMAT":
				diskonVoucher = 10000
				kodeDipakai = "HEMAT (-Rp 10.000)"
				fmt.Println("[INFO] Voucher HEMAT berhasil diterapkan!")
				selesaiVoucher = true
			case "BATAL":
				fmt.Println("[INFO] Penggunaan voucher dibatalkan.")
				selesaiVoucher = true
			default:
				fmt.Println("[ERROR] Kode voucher tidak ditemukan! Coba lagi atau ketik 'BATAL'.")
			}
		}
	}

	// Kalkulasi total akhir
	totalBayar := subtotal - nominalDiskon - diskonVoucher
	if totalBayar < 0 {
		totalBayar = 0
	}

	fmt.Printf("\nTotal yang harus dibayar: %s\n", formatRupiah(totalBayar))

	// Input pembayaran tunai & hitung kembalian
	var uangTunai float64
	for {
		uangTunai = inputFloatPositif("Masukkan Uang Tunai   : Rp ")
		if uangTunai < totalBayar {
			fmt.Printf("[ERROR] Uang tunai kurang! Minimal pembayaran adalah %s.\n", formatRupiah(totalBayar))
			continue
		}
		break
	}
	kembalian := uangTunai - totalBayar

	// Cetak Struk Akhir
	fmt.Println("\n==========================================")
	fmt.Println("              STRUK PEMBAYARAN            ")
	fmt.Println("==========================================")
	for i := 0; i < len(keranjang); i++ {
		totalItem := keranjang[i].Harga * float64(keranjang[i].Jumlah)
		fmt.Printf("%d. %s\n", i+1, keranjang[i].Nama)
		fmt.Printf("   %d x %s = %s\n", keranjang[i].Jumlah, formatRupiah(keranjang[i].Harga), formatRupiah(totalItem))
	}
	fmt.Println("------------------------------------------")
	fmt.Printf("Subtotal         : %s\n", formatRupiah(subtotal))
	fmt.Printf("Diskon (%.0f%%)     : -%s\n", persenDiskon*100, formatRupiah(nominalDiskon))
	if diskonVoucher > 0 {
		fmt.Printf("Voucher [%s] : -%s\n", kodeDipakai, formatRupiah(diskonVoucher))
	}
	fmt.Println("------------------------------------------")
	fmt.Printf("TOTAL BAYAR      : %s\n", formatRupiah(totalBayar))
	fmt.Printf("Tunai            : %s\n", formatRupiah(uangTunai))
	fmt.Printf("Kembalian        : %s\n", formatRupiah(kembalian))
	fmt.Println("==========================================")
	fmt.Println(" Terima Kasih Telah Berbelanja di TrioMart!")
	fmt.Println("==========================================")
}
