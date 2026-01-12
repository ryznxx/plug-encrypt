# plug-encrypt

Minimalist file encryption tool written in Go, using AES-GCM for authenticated encryption.

Project ini fokus ke satu hal: enkripsi dan dekripsi file dengan benar, aman, dan tanpa ribet.
Sekarang sudah tersedia dalam bentuk CLI.

---

## Overview

plug-encrypt mengenkripsi file sebagai data mentah (byte), jadi tidak peduli format file apa pun.
Image, video, zip, pdf, executable, semua diperlakukan sama.

---

## Features

- AES-GCM authenticated encryption
- Support semua jenis file
- Output file bebas (ekstensi apa pun)
- Integrity check otomatis
- Tersedia CLI
- Cepat dan ringan

---

## CLI Usage

### Encrypt file
```bash
go run . -l me.txt -e -o x.jem
````

### Decrypt file

```bash
go run . -l x.jem -d -o x.txt
```

Keterangan flag:

* `-l` : lokasi file input
* `-e` : mode encrypt
* `-d` : mode decrypt
* `-o` : file output

Nama file output dan ekstensi sepenuhnya bebas.

---

## Build Binary

```bash
go build -o plug-encrypt
```

Contoh penggunaan setelah build:

```bash
./plug-encrypt -l secret.pdf -e -o secret.enc
./plug-encrypt -l secret.enc -d -o secret.pdf
```

---

## How It Works

Struktur file terenkripsi:

```
[ nonce | ciphertext | authentication tag ]
```

* Nonce dibuat secara acak setiap proses enkripsi
* Ciphertext adalah isi file yang sudah terenkripsi
* Authentication tag digunakan untuk verifikasi keaslian data

Jika file diubah sedikit saja, proses dekripsi akan gagal.

---

## Tech Stack

* Language: Go
* Crypto packages:

  * crypto/aes
  * crypto/cipher
  * crypto/rand
* Encryption mode: AES-GCM

---

## Key Requirements

Panjang key yang valid:

* 16 byte (AES-128)
* 24 byte (AES-192)
* 32 byte (AES-256)

Key untuk encrypt dan decrypt harus identik.
Jangan hardcode key untuk penggunaan serius atau production.

---

## Project Status

Core encryption dan decryption logic sudah stabil.
CLI sudah tersedia.
Belum ada config file dan key management.
Cocok sebagai tool CLI sederhana atau fondasi sistem enkripsi sendiri.

---

## License

MIT License.
Gunakan dengan risiko sendiri.

