# Cara Testing Auto Clipper - YouTube ke TikTok

## 🎯 Apa yang Dilakukan?

Sistem ini akan:
1. **Download** 1 video YouTube per hari (limit harian)
2. **Analisis** dengan AI Gemini format Indonesia
3. **Potong** jadi 3-6 clip per video (1-5 menit)
4. **Ubah** ke format vertikal TikTok (9:16)
5. **Buat** caption otomatis bahasa Indonesia
6. **Simpan** hasil di folder `data/temp/`

⚠️ **PENTING: Hanya 1 video per hari bisa diproses!**

## 🚀 Cara Pakai (Super Mudah!)

### 1. Test dengan 1 Video YouTube

```bash
go run test_single_url.go "https://www.youtube.com/watch?v=_4ZZs3y8x60"
```

**Atau video lain:**
```bash
go run test_single_url.go "https://www.youtube.com/watch?v=VIDEO_ID_DISINI"
```

### 2. Test Langsung Pipeline

```bash
go run test_pipeline.go "https://www.youtube.com/watch?v=_4ZZs3y8x60"
```

## 📋 Contoh Hasil

**Input:** 1 Video YouTube per hari  
**Output:** 3-6 clip TikTok siap upload

```
data/temp/clip_1.mp4  (3 menit - Alasan Tertarik)
data/temp/clip_2.mp4  (5 menit - Insiden Hotel)  
data/temp/clip_3.mp4  (2 menit - Reaksi Pagi Hari)
data/temp/clip_4.mp4  (4 menit - Drama Cemburu)
```

**Caption otomatis:**
- "Impianmu lebih besar dari keraguanmu. Bangkit! 🔥 #MotivasiDiri #NeverGiveUp"
- "Stop scrolling, start doing! 🔥 #Motivasi #ActionTime #GoForIt"

## ⚡ Proses Otomatis

1. **Download** (2-3 menit) - Ambil 1 video harian
2. **AI Analysis** (10 detik) - Analisis format Indonesia  
3. **Video Processing** (3-5 menit) - Potong 3-6 clip
4. **Caption Generation** (10 detik) - Caption Indonesia
5. **Done!** - Multiple clip siap upload TikTok

## 🎬 Hasil Akhir

- **Format:** MP4 vertikal (1080x1920)
- **Durasi:** 1-5 menit per clip
- **Kualitas:** HD siap TikTok
- **Caption:** Bahasa Indonesia + hashtag
- **Lokasi:** `data/temp/clip_*.mp4`

## 🔧 Troubleshooting

**Error download?**
```bash
# Install yt-dlp dulu
pip install yt-dlp
```

**Error FFmpeg?**
```bash
# Install FFmpeg
brew install ffmpeg  # macOS
sudo apt install ffmpeg  # Ubuntu
```

**Daily limit error?**
- Hanya 1 video per hari bisa diproses
- Tunggu sampai besok untuk video baru
- Gunakan cache untuk video yang sudah dianalisis

**Gemini API error?**
- Cek API key di file `.env`

## ✅ Test Berhasil Jika:

1. Muncul log "Pipeline completed successfully!"
2. Ada file `clip_1.mp4`, `clip_2.mp4`, dll di `data/temp/`
3. Setiap clip punya caption Indonesia
4. Format video 9:16 (vertikal)

**Selesai! Clip siap upload ke TikTok! 🎉**