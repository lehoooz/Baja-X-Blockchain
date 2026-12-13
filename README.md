# Baja-X Blockchain

Prototipe private blockchain untuk game Baja-X. Kejadian di dalam game,
seperti masuk level, mendapat skin, mengalahkan bos, dan menyelesaikan
speedrun, dicatat sebagai blok yang saling terhubung lewat hash SHA-256.
Dashboard web menampilkan status rantai, papan peringkat speedrun tercepat,
dan daftar bloknya.

Project ini dibuat untuk demo rekognisi mata kuliah Teknologi Blockchain.
Ini prototipe lokal dengan satu node, bukan jaringan blockchain publik.

## Cara menjalankan

Butuh Go 1.23 atau lebih baru.

```bash
go run ./cmd/server
```

Lalu buka http://localhost:8080 di browser.

Rantai tersimpan di `data/chain.json`, jadi rekor speedrun tidak hilang
saat server dimatikan. Hapus file itu atau klik Reset di dashboard untuk
mulai dari awal.

Menjalankan test:

```bash
go test ./...
```

## Arsitektur

```
cmd/server/            titik masuk, menyalakan server HTTP
internal/blockchain/   mesin rantai: blok, hash, proof of work, validasi, papan peringkat
internal/store/        penyimpanan rantai ke file JSON
internal/httpapi/      rute API dan penyajian dashboard
web/                   dashboard: index.html, style.css, app.js
unity/                 BlockchainClient.cs untuk ditempel ke project Unity Baja-X
```

Backend memakai library standar Go saja, tanpa framework, supaya alurnya
gampang diikuti. File web disematkan ke binary dengan `go:embed`, jadi
server bisa dijalankan dari folder mana saja.

## API

| Method | Rute | Keterangan |
| --- | --- | --- |
| GET | `/api/blocks` | semua blok, status valid, jumlah blok |
| GET | `/api/leaderboard` | catatan speedrun urut tercepat |
| POST | `/api/events` | catat kejadian game sebagai blok baru |
| POST | `/api/demo/tamper` | simulasi mengubah data blok lama |
| POST | `/api/demo/reset` | kembalikan rantai ke keadaan awal |

Contoh mencatat speedrun:

```bash
curl -X POST http://localhost:8080/api/events \
  -H "Content-Type: application/json" \
  -d '{"type":"speedrun","player":"Pemain 1","detail":"Speedrun selesai","duration_seconds":151.25}'
```

Jenis kejadian yang diterima: `level_enter`, `skin`, `boss_defeated`,
`speedrun`, dan `manual`.

## Sambungan ke Unity

1. Jalankan node blockchain lebih dulu.
2. Salin `unity/BlockchainClient.cs` ke `Assets/ARQuiz/` di project Baja-X.
3. Tempel komponennya ke object `MqttTest` di scene Level1.
4. Isi nama pemain di Inspector.
5. Play. Timer speedrun jalan sejak masuk level, tekan **F** saat finish
   untuk mencatat waktunya, tekan **K** untuk catatan skin dari peti harta.
   Blok bos tercatat otomatis saat bos mati.

## Cara kerja dan batasannya

Tiap blok berisi kejadian, waktu, hash blok sebelumnya, dan hash dirinya
yang dihitung dengan SHA-256. Blok baru ditambang dengan proof of work
sederhana, mencari nonce sampai hash diawali `000`. Kalau data blok lama
diubah, hashnya tidak cocok lagi dan dashboard menunjukkan rantai rusak.
Tombol Simulasi Ubah Data menunjukkan hal itu.

Batasan yang jujur: blockchain di sini menjamin catatan tidak diubah
setelah tercatat, tetapi tidak menjamin catatan itu jujur sejak awal,
karena yang mengirim kejadian adalah game di laptop pemain sendiri.
Nodenya juga hanya satu dan berjalan lokal, tanpa konsensus antar node
seperti blockchain publik. Pengembangan berikutnya bisa berupa banyak
node yang saling menyinkronkan rantai dan tanda tangan digital per pemain.
