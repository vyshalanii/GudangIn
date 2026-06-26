package main

import "fmt"

const maksBarang = 100
const maksRiwayat = 200

type barang struct {
	kode  string
	nama  string
	stok  int
	harga int
}

type transaksi struct {
	kode      string
	nama      string
	jenis     string
	jumlah    int
	stokAkhir int
}

var gudang [maksBarang]barang
var riwayat [maksRiwayat]transaksi

var nBarang int
var nRiwayat int

func garis() {
	fmt.Println("===================================")
}

func menu() {
	garis()
	fmt.Println("+++ GudangIn +++")
	garis()
	fmt.Println("1. Tambah Barang")
	fmt.Println("2. Ubah Barang")
	fmt.Println("3. Hapus Barang")
	fmt.Println("4. Lihat Semua Barang")
	fmt.Println("5. Catat Barang Masuk")
	fmt.Println("6. Catat Barang Keluar")
	fmt.Println("7. Lihat Riwayat Stok")
	fmt.Println("8. Cari Barang")
	fmt.Println("9. Cari Cepat Barang")
	fmt.Println("10. Urutkan Stok Paling Sedikit")
	fmt.Println("11. Urutkan Stok Paling Banyak")
	fmt.Println("12. Statistik Gudang")
	fmt.Println("0. Keluar")
	garis()
}

func tampilSatu(b barang) {
	fmt.Println("Kode  :", b.kode)
	fmt.Println("Nama  :", b.nama)
	fmt.Println("Stok  :", b.stok)
	fmt.Println("Harga : Rp", b.harga)
}

func lihatBarang() {
	if nBarang == 0 {
		fmt.Println("Data barang masih kosong.")
		return
	}

	garis()
	fmt.Println("DATA BARANG")
	garis()

	for i := 0; i < nBarang; i++ {
		fmt.Println("Barang ke-", i+1)
		tampilSatu(gudang[i])
		garis()
	}
}

func cariKode(kode string) int {
	for i := 0; i < nBarang; i++ {
		if gudang[i].kode == kode {
			return i
		}
	}

	return -1
}

func tambahBarang() {
	var kode, nama string
	var stok, harga int

	if nBarang == maksBarang {
		fmt.Println("Data barang sudah penuh.")
		return
	}

	fmt.Print("Kode barang: ")
	fmt.Scan(&kode)

	if cariKode(kode) != -1 {
		fmt.Println("Kode barang sudah ada.")
		return
	}

	fmt.Print("Nama barang: ")
	fmt.Scan(&nama)

	fmt.Print("Stok barang: ")
	fmt.Scan(&stok)

	fmt.Print("Harga barang: ")
	fmt.Scan(&harga)

	if stok < 0 {
		fmt.Println("Stok tidak boleh negatif.")
		return
	}

	if harga <= 0 {
		fmt.Println("Harga harus lebih dari 0.")
		return
	}

	gudang[nBarang] = barang{kode, nama, stok, harga}
	nBarang++

	fmt.Println("Barang berhasil ditambahkan.")
}

func ubahBarang() {
	var kode, namaBaru string
	var stokBaru, hargaBaru int

	fmt.Print("Kode barang yang diubah: ")
	fmt.Scan(&kode)

	posisi := cariKode(kode)

	if posisi == -1 {
		fmt.Println("Barang tidak ditemukan.")
		return
	}

	fmt.Println("Data lama:")
	tampilSatu(gudang[posisi])

	fmt.Print("Nama baru: ")
	fmt.Scan(&namaBaru)

	fmt.Print("Stok baru: ")
	fmt.Scan(&stokBaru)

	fmt.Print("Harga baru: ")
	fmt.Scan(&hargaBaru)

	if stokBaru < 0 {
		fmt.Println("Stok tidak boleh negatif.")
		return
	}

	if hargaBaru <= 0 {
		fmt.Println("Harga harus lebih dari 0.")
		return
	}

	gudang[posisi].nama = namaBaru
	gudang[posisi].stok = stokBaru
	gudang[posisi].harga = hargaBaru

	fmt.Println("Barang berhasil diubah.")
}

func hapusBarang() {
	var kode string

	fmt.Print("Kode barang yang dihapus: ")
	fmt.Scan(&kode)

	posisi := cariKode(kode)

	if posisi == -1 {
		fmt.Println("Barang tidak ditemukan.")
		return
	}

	for i := posisi; i < nBarang-1; i++ {
		gudang[i] = gudang[i+1]
	}

	nBarang--

	fmt.Println("Barang berhasil dihapus.")
}

func tambahRiwayat(kode string, nama string, jenis string, jumlah int, stokAkhir int) {
	if nRiwayat == maksRiwayat {
		fmt.Println("Riwayat sudah penuh.")
		return
	}

	riwayat[nRiwayat] = transaksi{kode, nama, jenis, jumlah, stokAkhir}
	nRiwayat++
}

func barangMasuk() {
	var kode string
	var jumlah int

	fmt.Print("Kode barang: ")
	fmt.Scan(&kode)

	posisi := cariKode(kode)

	if posisi == -1 {
		fmt.Println("Barang tidak ditemukan.")
		return
	}

	fmt.Print("Jumlah barang masuk: ")
	fmt.Scan(&jumlah)

	if jumlah <= 0 {
		fmt.Println("Jumlah harus lebih dari 0.")
		return
	}

	gudang[posisi].stok = gudang[posisi].stok + jumlah

	tambahRiwayat(
		gudang[posisi].kode,
		gudang[posisi].nama,
		"Masuk",
		jumlah,
		gudang[posisi].stok,
	)

	fmt.Println("Barang masuk berhasil dicatat.")
}

func barangKeluar() {
	var kode string
	var jumlah int

	fmt.Print("Kode barang: ")
	fmt.Scan(&kode)

	posisi := cariKode(kode)

	if posisi == -1 {
		fmt.Println("Barang tidak ditemukan.")
		return
	}

	fmt.Print("Jumlah barang keluar: ")
	fmt.Scan(&jumlah)

	if jumlah <= 0 {
		fmt.Println("Jumlah harus lebih dari 0.")
		return
	}

	if jumlah > gudang[posisi].stok {
		fmt.Println("Stok tidak cukup.")
		return
	}

	gudang[posisi].stok = gudang[posisi].stok - jumlah

	tambahRiwayat(
		gudang[posisi].kode,
		gudang[posisi].nama,
		"Keluar",
		jumlah,
		gudang[posisi].stok,
	)

	fmt.Println("Barang keluar berhasil dicatat.")
}

func lihatRiwayat() {
	if nRiwayat == 0 {
		fmt.Println("Belum ada riwayat stok.")
		return
	}

	garis()
	fmt.Println("RIWAYAT STOK")
	garis()

	for i := 0; i < nRiwayat; i++ {
		fmt.Println("Riwayat ke-", i+1)
		fmt.Println("Kode       :", riwayat[i].kode)
		fmt.Println("Nama       :", riwayat[i].nama)
		fmt.Println("Jenis      :", riwayat[i].jenis)
		fmt.Println("Jumlah     :", riwayat[i].jumlah)
		fmt.Println("Stok Akhir :", riwayat[i].stokAkhir)
		garis()
	}
}

func cariBarang() {
	var kata string
	var ketemu bool

	if nBarang == 0 {
		fmt.Println("Data barang masih kosong.")
		return
	}

	fmt.Print("Masukkan kode atau nama barang: ")
	fmt.Scan(&kata)

	ketemu = false

	for i := 0; i < nBarang; i++ {
		if gudang[i].kode == kata || gudang[i].nama == kata {
			fmt.Println("Barang ditemukan:")
			tampilSatu(gudang[i])
			garis()
			ketemu = true
		}
	}

	if ketemu == false {
		fmt.Println("Barang tidak ditemukan.")
	}
}

func salinGudang() [maksBarang]barang {
	var salinan [maksBarang]barang

	for i := 0; i < nBarang; i++ {
		salinan[i] = gudang[i]
	}

	return salinan
}

func urutKode(data *[maksBarang]barang) {
	for i := 0; i < nBarang-1; i++ {
		kecil := i

		for j := i + 1; j < nBarang; j++ {
			if (*data)[j].kode < (*data)[kecil].kode {
				kecil = j
			}
		}

		temp := (*data)[i]
		(*data)[i] = (*data)[kecil]
		(*data)[kecil] = temp
	}
}

func cariCepat() {
	var kode string
	var data [maksBarang]barang
	var kiri, kanan, tengah int
	var hasil int

	if nBarang == 0 {
		fmt.Println("Data barang masih kosong.")
		return
	}

	data = salinGudang()
	urutKode(&data)

	fmt.Print("Masukkan kode barang: ")
	fmt.Scan(&kode)

	kiri = 0
	kanan = nBarang - 1
	hasil = -1

	for kiri <= kanan && hasil == -1 {
		tengah = (kiri + kanan) / 2

		if data[tengah].kode == kode {
			hasil = tengah
		} else if kode < data[tengah].kode {
			kanan = tengah - 1
		} else {
			kiri = tengah + 1
		}
	}

	if hasil == -1 {
		fmt.Println("Barang tidak ditemukan.")
	} else {
		fmt.Println("Barang ditemukan:")
		tampilSatu(data[hasil])
	}
}

func urutStokSedikit() {
	for i := 0; i < nBarang-1; i++ {
		kecil := i

		for j := i + 1; j < nBarang; j++ {
			if gudang[j].stok < gudang[kecil].stok {
				kecil = j
			}
		}

		temp := gudang[i]
		gudang[i] = gudang[kecil]
		gudang[kecil] = temp
	}

	fmt.Println("Barang berhasil diurutkan dari stok paling sedikit.")
	lihatBarang()
}

func urutStokBanyak() {
	for i := 1; i < nBarang; i++ {
		temp := gudang[i]
		j := i - 1

		for j >= 0 && gudang[j].stok < temp.stok {
			gudang[j+1] = gudang[j]
			j--
		}

		gudang[j+1] = temp
	}

	fmt.Println("Barang berhasil diurutkan dari stok paling banyak.")
	lihatBarang()
}

func statistik() {
	var total int
	var stokMin int

	if nBarang == 0 {
		fmt.Println("Data barang masih kosong.")
		return
	}

	total = 0
	stokMin = gudang[0].stok

	for i := 0; i < nBarang; i++ {
		total = total + gudang[i].stok*gudang[i].harga

		if gudang[i].stok < stokMin {
			stokMin = gudang[i].stok
		}
	}

	garis()
	fmt.Println("STATISTIK GUDANG")
	garis()
	fmt.Println("Total nilai aset gudang: Rp", total)
	fmt.Println("Stok paling sedikit    :", stokMin)
	garis()

	fmt.Println("Barang dengan stok paling sedikit:")

	for i := 0; i < nBarang; i++ {
		if gudang[i].stok == stokMin {
			tampilSatu(gudang[i])
			garis()
		}
	}
}

func main() {
	var pilih int

	for {
		menu()

		fmt.Print("Pilih menu: ")
		fmt.Scan(&pilih)

		if pilih == 1 {
			tambahBarang()
		} else if pilih == 2 {
			ubahBarang()
		} else if pilih == 3 {
			hapusBarang()
		} else if pilih == 4 {
			lihatBarang()
		} else if pilih == 5 {
			barangMasuk()
		} else if pilih == 6 {
			barangKeluar()
		} else if pilih == 7 {
			lihatRiwayat()
		} else if pilih == 8 {
			cariBarang()
		} else if pilih == 9 {
			cariCepat()
		} else if pilih == 10 {
			urutStokSedikit()
		} else if pilih == 11 {
			urutStokBanyak()
		} else if pilih == 12 {
			statistik()
		} else if pilih == 0 {
			fmt.Println("Program selesai.")
			break
		} else {
			fmt.Println("Pilihan tidak valid.")
		}
	}
}