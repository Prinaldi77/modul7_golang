package config

import (
	"fmt"

	"project-golang-perpus/models"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDB() {
	dsn := "root:@tcp(127.0.0.1:3306)/dbperpus?charset=utf8mb4&parseTime=True&loc=Local"

	database, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		panic("Koneksi database gagal")
	}

	// Buat tabel secara eksplisit dengan SQL langsung (tanpa FK constraint GORM)
	sqls := []string{
		`CREATE TABLE IF NOT EXISTS tb_admin (
			id_admin INT AUTO_INCREMENT PRIMARY KEY,
			username VARCHAR(100) NOT NULL,
			password VARCHAR(255) NOT NULL,
			nama VARCHAR(100) NOT NULL
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;`,

		`CREATE TABLE IF NOT EXISTS tb_siswa (
			id_siswa INT AUTO_INCREMENT PRIMARY KEY,
			nis VARCHAR(50),
			nama VARCHAR(100),
			jenis_kelamin VARCHAR(20),
			kelas VARCHAR(20),
			alamat TEXT,
			no_telp VARCHAR(20),
			status VARCHAR(20),
			foto VARCHAR(255)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;`,

		`CREATE TABLE IF NOT EXISTS tb_kategori (
			id_kategori INT AUTO_INCREMENT PRIMARY KEY,
			nama_kategori VARCHAR(100)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;`,

		`CREATE TABLE IF NOT EXISTS tb_rak (
			id_rak INT AUTO_INCREMENT PRIMARY KEY,
			nama_rak VARCHAR(100),
			lokasi VARCHAR(255)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;`,

		`CREATE TABLE IF NOT EXISTS tb_buku (
			id_buku VARCHAR(50) PRIMARY KEY,
			isbn VARCHAR(50),
			judul VARCHAR(255),
			pengarang VARCHAR(100),
			penerbit VARCHAR(100),
			tahun_terbit INT,
			stok INT DEFAULT 0,
			jumlah_buku_tersedia INT DEFAULT 0,
			jumlah_buku_dipinjam INT DEFAULT 0,
			id_rak INT,
			id_kategori INT,
			qr VARCHAR(255),
			cover VARCHAR(255)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;`,

		`CREATE TABLE IF NOT EXISTS tb_transaksi (
			id_transaksi INT AUTO_INCREMENT PRIMARY KEY,
			id_siswa INT,
			id_admin INT,
			tanggal_pinjam DATE,
			tgl_kembali DATE,
			status VARCHAR(10) DEFAULT 'P'
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;`,

		`CREATE TABLE IF NOT EXISTS tb_detail_transaksi (
			id_detail INT AUTO_INCREMENT PRIMARY KEY,
			id_transaksi INT,
			id_buku VARCHAR(50),
			jumlah INT DEFAULT 1,
			status_kembali VARCHAR(10) DEFAULT 'P',
			denda INT DEFAULT 0
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;`,

		`CREATE TABLE IF NOT EXISTS tb_buku_tamu (
			id_tamu INT AUTO_INCREMENT PRIMARY KEY,
			nama VARCHAR(100),
			instansi VARCHAR(100),
			keperluan TEXT,
			tanggal_kunjungan DATETIME
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;`,
	}

	for _, sql := range sqls {
		if err := database.Exec(sql).Error; err != nil {
			fmt.Println("Error creating table:", err)
		}
	}

	fmt.Println("Tables ready!")

	// Seed default admin if empty
	var adminCount int64
	database.Model(&models.Admin{}).Count(&adminCount)
	if adminCount == 0 {
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte("admin"), bcrypt.DefaultCost)
		if err == nil {
			database.Exec(
				"INSERT INTO tb_admin (username, password, nama) VALUES (?, ?, ?)",
				"admin", string(hashedPassword), "Administrator",
			)
			fmt.Println("Seeded: admin/admin")
		}
	}

	// Seed Kategori
	var katCount int64
	database.Model(&models.Kategori{}).Count(&katCount)
	if katCount == 0 {
		database.Exec(`INSERT INTO tb_kategori (nama_kategori) VALUES ('Fiksi'), ('Sains & Teknologi'), ('Sastra & Novel')`)
		fmt.Println("Seeded: kategori")
	}

	// Seed Rak
	var rakCount int64
	database.Model(&models.Rak{}).Count(&rakCount)
	if rakCount == 0 {
		database.Exec(`INSERT INTO tb_rak (nama_rak, lokasi) VALUES ('Rak A1', 'Lantai 1 - Depan'), ('Rak B2', 'Lantai 2 - Belakang')`)
		fmt.Println("Seeded: rak")
	}

	// Seed Buku
	var bukuCount int64
	database.Model(&models.Buku{}).Count(&bukuCount)
	if bukuCount == 0 {
		database.Exec(`INSERT INTO tb_buku (id_buku, isbn, judul, pengarang, penerbit, tahun_terbit, stok, jumlah_buku_tersedia, jumlah_buku_dipinjam, id_rak, id_kategori, qr, cover) VALUES
			('BK-01', '978-602-291-893-6', 'Laskar Pelangi', 'Andrea Hirata', 'Bentang Pustaka', 2005, 5, 5, 0, 1, 3, 'QR_BK-01', 'default-buku.png'),
			('BK-02', '978-623-00-1234-5', 'Belajar Pemrograman Go', 'John Doe', 'Elex Media', 2021, 3, 3, 0, 2, 2, 'QR_BK-02', 'default-buku.png'),
			('BK-03', '978-602-03-7672-5', 'Atomic Habits', 'James Clear', 'Gramedia', 2019, 4, 4, 0, 1, 1, 'QR_BK-03', 'default-buku.png'),
			('BK-04', '978-979-22-9971-0', 'Bumi Manusia', 'Pramoedya Ananta Toer', 'Hasta Mitra', 1980, 2, 2, 0, 2, 3, 'QR_BK-04', 'default-buku.png'),
			('BK-05', '978-602-06-4612-4', 'Clean Code', 'Robert C. Martin', 'Prentice Hall', 2008, 3, 3, 0, 2, 2, 'QR_BK-05', 'default-buku.png')`)
		fmt.Println("Seeded: buku")
	}

	// Seed Siswa
	var siswaCount int64
	database.Model(&models.Siswa{}).Count(&siswaCount)
	if siswaCount == 0 {
		database.Exec(`INSERT INTO tb_siswa (nis, nama, jenis_kelamin, kelas, alamat, no_telp, status, foto) VALUES
			('10123001', 'Aldi Prinaldi', 'Laki-laki', 'XI IPA 1', 'Bandung', '08123456789', 'Aktif', 'default.png'),
			('10123002', 'Budi Santoso', 'Laki-laki', 'XI IPS 2', 'Jakarta', '08129876543', 'Aktif', 'default.png'),
			('10123003', 'Siti Rahayu', 'Perempuan', 'X IPA 2', 'Bekasi', '08119876543', 'Aktif', 'default.png')`)
		fmt.Println("Seeded: siswa")
	}

	fmt.Println("Database Connected!")
	DB = database
}
