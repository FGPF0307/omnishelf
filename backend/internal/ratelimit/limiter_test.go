package ratelimit

import (
	"testing"
	"time"
)

func limiterTes() (*LoginLimiter, *time.Time) {
	sekarang := time.Date(2026, 12, 6, 10, 0, 0, 0, time.UTC)
	l := NewLoginLimiter(5, 15*time.Minute)
	l.now = func() time.Time { return sekarang }
	return l, &sekarang
}

func TestLimiter_DiBawahBatasBelumDiblokir(t *testing.T) {
	l, _ := limiterTes()
	for i := 0; i < 4; i++ {
		l.Fail("a")
	}
	if _, blocked := l.Blocked("a"); blocked {
		t.Fatal("4 kegagalan seharusnya belum diblokir")
	}
}

func TestLimiter_KegagalanKelimaMemblokir(t *testing.T) {
	l, _ := limiterTes()
	for i := 0; i < 5; i++ {
		l.Fail("a")
	}
	wait, blocked := l.Blocked("a")
	if !blocked {
		t.Fatal("5 kegagalan seharusnya diblokir")
	}
	if wait != 15*time.Minute {
		t.Errorf("waktu tunggu = %v, seharusnya 15 menit", wait)
	}
}

func TestLimiter_BukaSetelahJendelaHabis(t *testing.T) {
	l, sekarang := limiterTes()
	for i := 0; i < 5; i++ {
		l.Fail("a")
	}
	*sekarang = sekarang.Add(15*time.Minute + time.Second)

	if _, blocked := l.Blocked("a"); blocked {
		t.Fatal("setelah 15 menit seharusnya sudah tidak diblokir")
	}
}

func TestLimiter_ResetMenghapusCatatan(t *testing.T) {
	l, _ := limiterTes()
	for i := 0; i < 5; i++ {
		l.Fail("a")
	}
	l.Reset("a")
	if _, blocked := l.Blocked("a"); blocked {
		t.Fatal("setelah Reset seharusnya tidak diblokir")
	}
}

func TestLimiter_KunciBerbedaTerpisah(t *testing.T) {
	l, _ := limiterTes()
	for i := 0; i < 5; i++ {
		l.Fail("a")
	}
	if _, blocked := l.Blocked("b"); blocked {
		t.Fatal("kunci lain tidak boleh ikut diblokir")
	}
}
