package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"strconv"
	"strings"
)

// ===================== HATALAR =====================
var errUrunBulunamadi = errors.New("ürün bulunamadı")

// ===================== MODEL =====================
type Urun struct {
	Kod   string
	Ad    string
	fiyat int64 // kuruş
	stok  int
}

func newUrun(kod string, ad string, fiyat int64, stok int) (*Urun, error) {
	if strings.TrimSpace(kod) == "" {
		return nil, fmt.Errorf("ürün kodu boş olamaz")
	}
	if strings.TrimSpace(ad) == "" {
		return nil, fmt.Errorf("ürün adı boş olamaz")
	}
	if fiyat <= 0 {
		return nil, fmt.Errorf("fiyat pozitif olmalı: %d", fiyat)
	}
	if stok < 0 {
		return nil, fmt.Errorf("stok negatif olamaz: %d", stok)
	}
	return &Urun{Kod: kod, Ad: ad, fiyat: fiyat, stok: stok}, nil
}

func (u *Urun) Stok() int {
	return u.stok
}

func (u *Urun) StokEkle(adet int) error {
	if adet <= 0 {
		return errors.New("eklenecek adet pozitif olmalı")
	}
	if adet > math.MaxInt-u.stok {
		return errors.New("stok değeri sınırı aşıyor")
	}
	u.stok += adet
	return nil
}

func (u *Urun) StokDus(adet int) error {
	if adet <= 0 {
		return errors.New("çıkarılacak adet pozitif olmalı")
	}
	if adet > u.stok {
		return fmt.Errorf("yeterli stok yok, mevcut stok: %d", u.stok)
	}
	u.stok -= adet
	return nil
}

func (u *Urun) String() string {
	return fmt.Sprintf("[%s] %s - %s - stok: %d", u.Kod, u.Ad, tlFormat(u.fiyat), u.stok)
}

// ===================== REPOSITORY =====================
type UrunDeposu interface {
	Bul(kod string) (*Urun, error)
	Kaydet(u *Urun) error
}

type BellekUrunDeposu struct {
	urunler map[string]*Urun
}

var _ UrunDeposu = (*BellekUrunDeposu)(nil)

func NewBellekUrunDeposu() *BellekUrunDeposu {
	return &BellekUrunDeposu{urunler: make(map[string]*Urun)}
}

func (d *BellekUrunDeposu) Kaydet(u *Urun) error {
	if u == nil {
		return errors.New("ürün nil olamaz")
	}
	if _, varMi := d.urunler[u.Kod]; varMi {
		return fmt.Errorf("bu kodla ürün zaten kayıtlı: %s", u.Kod)
	}
	d.urunler[u.Kod] = u
	return nil
}

func (d *BellekUrunDeposu) Bul(kod string) (*Urun, error) {
	u, varMi := d.urunler[kod]
	if !varMi {
		return nil, fmt.Errorf("%w: %s", errUrunBulunamadi, kod)
	}
	return u, nil
}

// ===================== YARDIMCILAR (UI) =====================
func tlFormat(kurus int64) string {
	isaret := ""
	if kurus < 0 {
		isaret = "-"
		kurus = -kurus
	}
	return fmt.Sprintf("%s%d.%02d TL", isaret, kurus/100, kurus%100)
}

func okuSatir(scanner *bufio.Scanner, istem string) (string, error) {
	fmt.Print(istem)
	if !scanner.Scan() {
		if err := scanner.Err(); err != nil {
			return "", err
		}
		return "", io.EOF
	}
	return strings.TrimSpace(scanner.Text()), nil
}

func okuInt(scanner *bufio.Scanner, istem string) (int, error) {
	deger, err := okuSatir(scanner, istem)
	if err != nil {
		return 0, err
	}
	sayi, err := strconv.Atoi(deger)
	if err != nil {
		return 0, fmt.Errorf("%q geçerli bir tam sayı değil", deger)
	}
	return sayi, nil
}
func okuInt64(scanner *bufio.Scanner, istem string) (int64, error) {
	deger, err := okuSatir(scanner, istem)
	if err != nil {
		return 0, err
	}
	sayi, err := strconv.ParseInt(deger, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("%q geçerli bir tam sayı değil", deger)
	}
	return sayi, nil
}

// Depoda olmayan kod için kullanıcıdan bilgileri alıp yeni ürün oluşturur ve kaydeder.
func yeniUrunOlustur(scanner *bufio.Scanner, depo UrunDeposu, kod string) (*Urun, error) {
	ad, err := okuSatir(scanner, "Ürün adını giriniz: ")
	if err != nil {
		return nil, err
	}
	if ad == "" { // erken kontrol: kullanıcıya boşuna fiyat/stok sormayalım
		return nil, errors.New("ürün adı boş olamaz")
	}
	fiyat, err := okuInt64(scanner, "Ürün fiyatını kuruş olarak giriniz: ")
	if err != nil {
		return nil, err
	}
	stok, err := okuInt(scanner, "Başlangıç stok miktarını giriniz: ")
	if err != nil {
		return nil, err
	}
	u, err := newUrun(kod, ad, fiyat, stok)
	if err != nil {
		return nil, err
	}
	if err := depo.Kaydet(u); err != nil {
		return nil, err
	}
	return u, nil
}

// Başlangıç ürününü oluşturup kaydeder; hata olursa yazdırır ama programı durdurmaz.
func urunEkle(depo UrunDeposu, kod, ad string, fiyat int64, stok int) {
	u, err := newUrun(kod, ad, fiyat, stok)
	if err != nil {
		fmt.Printf("Beklenen hata (%s): %v\n", kod, err)
		return
	}
	if err := depo.Kaydet(u); err != nil {
		fmt.Printf("Beklenen hata (%s): %v\n", kod, err)
		return
	}
	fmt.Println("Kaydedildi:", u)
}

func main() {

	var depo UrunDeposu = NewBellekUrunDeposu()

	fmt.Println("--- Başlangıç kayıtları ---")
	urunEkle(depo, "K001", "Kalem", 1250, 40)
	urunEkle(depo, "D001", "Defter", 4500, 15)
	urunEkle(depo, "S001", "Silgi", -500, 10) // negatif fiyat → hata
	urunEkle(depo, "K001", "Kalem 2", 999, 5) // tekrar eden kod → hata
	fmt.Println()

	scanner := bufio.NewScanner(os.Stdin)

	kod, err := okuSatir(scanner, "Ürün kodunu giriniz: ")
	if err != nil {
		fmt.Println("Girdi okunamadı:", err)
		return
	}
	if kod == "" {
		fmt.Println("Hata: ürün kodu boş olamaz")
		return
	}

	urun, err := depo.Bul(kod)
	if errors.Is(err, errUrunBulunamadi) {
		fmt.Println("Bu kod depoda yok. Yeni ürün kaydı oluşturulacak.")
		yeni, err := yeniUrunOlustur(scanner, depo, kod)
		if err != nil {
			fmt.Println("Hata:", err)
			return
		}
		kayitli, _ := depo.Bul(kod)
		fmt.Println("Yeni ürün kaydedildi:", yeni)
		fmt.Println("Depodaki kayıt:", kayitli)
		return
	}
	if err != nil {
		fmt.Println("Hata:", err)
		return
	}
	fmt.Println("Bulundu:", urun)

	secim, err := okuInt(scanner, "1) Stok ekle  2) Stok çıkar  Seçiminiz: ")
	if err != nil {
		fmt.Println("Hata:", err)
		return
	}
	if secim != 1 && secim != 2 {
		fmt.Printf("Hata: geçersiz seçim: %d\n", secim)
		return
	}

	adet, err := okuInt(scanner, "Adet: ")
	if err != nil {
		fmt.Println("Hata:", err)
		return
	}

	if secim == 1 {
		err = urun.StokEkle(adet)
	} else {
		err = urun.StokDus(adet)
	}
	if err != nil {
		fmt.Println("Hata:", err)
		return
	}

	// Depodan tekrar okuyarak güncellemenin kalıcı olduğunu doğrula
	guncel, _ := depo.Bul(kod)
	fmt.Println("İşlem başarılı. Depodaki son durum:", guncel)
}
