# PDF to EPUB/AZW3 Converter

แปลง PDF ภาษาไทยเป็น EPUB, AZW3 (Kindle) หรือ DOCX พร้อมแก้ไขตัวอักษร PUA และรองรับ OCR สำหรับ scanned PDF

## 📦 เครื่องมือที่มี

### Go Version (แนะนำ - รวดเร็ว) ⭐️
**ไฟล์:** `main` (Go executable)  
**รองรับ:** Text-based PDF → EPUB, AZW3 (Kindle)  

**คุณสมบัติพิเศษ:**
- 🎨 ดึงหน้าปกจาก PDF อัตโนมัติ
- 📝 จัดย่อหน้าภาษาไทยให้สวยงาม
- 📖 เพิ่ม metadata สำหรับ preview ใน Kindle/e-readers
- ⚡️ รวดเร็ว (9,479 หน้า ใน ~2 นาที)

**การใช้งาน:**
```bash
# แปลงเป็น EPUB (default) + หน้าปก + metadata
./main -i myfile.pdf

# แปลงเป็น AZW3 (Amazon Kindle) + หน้าปก + metadata
./main -i myfile.pdf -t azw3

# กำหนดชื่อไฟล์ output
./main -i myfile.pdf -o mybook.epub

# ดูตัวเลือกทั้งหมด
./main -h
```

**Flags:**
- `-i, --input`: ไฟล์ PDF ที่ต้องการแปลง (required)
- `-o, --output`: ชื่อไฟล์ output (optional)
- `-t, --type`: รูปแบบ output: `epub` หรือ `azw3` (default: epub)

**Requirements สำหรับ AZW3:**
```bash
# macOS
brew install calibre

# Linux
sudo apt install calibre
```

### Python Version (รองรับ OCR และ DOCX)

**ไฟล์:**
- `pdf2epub.py` - แปลง PDF เป็น EPUB
- `pdf2docx.py` - แปลง PDF เป็น DOCX  
- `pdf2epub_ocr.py` - แปลง scanned PDF ด้วย OCR

**การใช้งาน:**
```bash
# ติดตั้ง dependencies
pip3 install PyMuPDF EbookLib python-docx pillow pytesseract

# แปลงเป็น EPUB
python3 pdf2epub.py myfile.pdf

# แปลงเป็น DOCX
python3 pdf2docx.py myfile.pdf

# แปลง scanned PDF ด้วย OCR
python3 pdf2epub_ocr.py rachan01.pdf
```

## 🚀 การติดตั้ง

### Go Version

```bash
# Build (ถ้ายังไม่มี executable)
cd pdf-converter
go build -o main main.go
chmod +x main
mv main ../
```

**สำหรับ AZW3 support:**
```bash
# macOS
brew install calibre

# Linux
sudo apt install calibre
```

### Python Version

```bash
# ติดตั้ง Python libraries
pip3 install PyMuPDF EbookLib python-docx pillow pytesseract

# สำหรับ OCR
brew install tesseract tesseract-lang  # macOS
sudo apt install tesseract-ocr tesseract-ocr-tha  # Linux
```

## ✨ คุณสมบัติ

✅ แปลง PDF เป็น EPUB  
✅ แปลง PDF เป็น AZW3 (Amazon Kindle format)  
✅ **ดึงหน้าปกจาก PDF อัตโนมัติ** 🎨  
✅ **จัดย่อหน้าภาษาไทยให้สวยงาม** 📝  
✅ **เพิ่ม metadata (Title, Author, Description, UUID)** 📖  
✅ แปลง PDF เป็น DOCX (Python version)  
✅ แก้ไขตัวอักษรภาษาไทย PUA characters  
✅ แบ่งบทอัตโนมัติ (บทที่, ตอนที่, ภาคที่, อารัมภบท)  
✅ รองรับ OCR สำหรับ scanned PDF (Python version)  

## 📚 ตัวอย่างการใช้งาน

### Go Version (เร็วที่สุด)
```bash
# แปลง Martial.pdf → EPUB พร้อมหน้าปก + metadata
./main -i Martial.pdf

# แปลงเป็น AZW3 สำหรับ Kindle พร้อมหน้าปก
./main -i Martial.pdf -t azw3

# กำหนดชื่อ output
./main -i book.pdf -o my-ebook.epub
```

### Python Version
```bash
# Text-based PDF → EPUB
python3 pdf2epub.py book.pdf

# Text-based PDF → DOCX
python3 pdf2docx.py book.pdf

# Scanned PDF → EPUB (OCR)
python3 pdf2epub_ocr.py scanned-book.pdf
```

## 🆚 เลือกใช้เวอร์ชันไหนดี?

| Feature | Go Version | Python Version |
|---------|-----------|----------------|
| ความเร็ว | ⚡️ เร็วมาก (~2 นาที/9,479 หน้า) | 🐌 ช้ากว่า (~10 นาที) |
| ขนาดไฟล์ | 📦 16MB (standalone) | 📦 เล็ก (script) |
| รองรับ EPUB | ✅ + หน้าปก + metadata | ✅ ธรรมดา |
| รองรับ AZW3 (Kindle) | ✅ + หน้าปก + metadata | ❌ ไม่รองรับ |
| รองรับ DOCX | ❌ | ✅ รองรับ |
| รองรับ OCR | ❌ | ✅ รองรับ |
| จัดย่อหน้า | ✅ รวมบรรทัดต่อเนื่อง | ❌ แยกทุกบรรทัด |
| Metadata | ✅ มี (Title, Author, UUID, etc.) | ❌ ไม่มี |
| หน้าปก | ✅ ดึงจาก PDF อัตโนมัติ | ❌ |
| Preview ใน Kindle | ✅ รองรับ | ⚠️ จำกัด |

**แนะนำ:**
- ใช้ **Go version** สำหรับ:
  - แปลง PDF → EPUB (เร็ว พร้อม metadata และหน้าปก)
  - แปลง PDF → AZW3 สำหรับ Kindle (คุณภาพสูงสุด)
- ใช้ **Python version** สำหรับ:
  - แปลงเป็น DOCX
  - Scanned PDF (ต้องการ OCR)

## 📝 ผลลัพธ์การทดสอบ

**ไฟล์ทดสอบ:** Martial.pdf (20MB, 9,479 หน้า, 1,384 บท)

| Tool | Output | ขนาดไฟล์ | หน้าปก | Metadata | เวลา |
|------|--------|----------|--------|----------|------|
| Go | Martial.epub | 8.4MB | ✅ | ✅ | ~2 นาที |
| Go | Martial.azw3 | 17MB | ✅ | ✅ | ~2 นาที |
| Python | book.epub | ~7MB | ❌ | ❌ | ~10 นาที |

## 📖 Metadata ที่เพิ่มใน EPUB/AZW3

```xml
<dc:identifier>urn:uuid:xxxxx</dc:identifier>
<dc:title>Martial</dc:title>
<dc:language>th</dc:language>
<dc:description>Converted from PDF to EPUB with Thai language support</dc:description>
<dc:creator>Unknown</dc:creator>
<meta name="cover" content="cover.png"></meta>
```

## 🎯 Format Comparison

| Format | ใช้กับ | ข้อดี | ข้อเสีย |
|--------|--------|-------|---------|
| EPUB | Kobo, Apple Books, Google Play Books | มาตรฐาน, รองรับหลายแพลตฟอร์ม, มี metadata | - |
| AZW3 | Amazon Kindle | เหมาะสำหรับ Kindle, preview ได้สวย, มี metadata | เฉพาะ Kindle |
| DOCX | Microsoft Word, Google Docs | แก้ไขได้ | ไม่เหมาะสำหรับ e-reader |

## 💡 เคล็ดลับ

1. **สำหรับ Kindle:** ใช้ `-t azw3` เพื่อผลลัพธ์ที่ดีที่สุด
2. **Preview ใน Kindle:** Metadata ทำให้ preview สมบูรณ์ (ชื่อ, ผู้แต่ง, ปก)
3. **จัดย่อหน้าสวย:** Go version รวมบรรทัดที่ต่อเนื่องกันอัตโนมัติ
4. **Scanned PDF:** ใช้ Python version พร้อม OCR
5. **แก้ไขข้อความ:** แปลงเป็น DOCX ด้วย Python

## 🎨 คุณสมบัติพิเศษ

### 1. หน้าปกอัตโนมัติ
- 📄 ดึงจากหน้าแรกของ PDF
- 🖼️ บันทึกเป็น PNG คุณภาพสูง
- 📚 ใส่ใน EPUB/AZW3 โดยอัตโนมัติ

### 2. จัดย่อหน้าอัจฉริยะ
- 🔍 รวมบรรทัดที่ต่อเนื่องกัน
- 📏 ตรวจจับ paragraph break อัตโนมัติ
- 🚫 ไม่เว้นวรรคระหว่างบรรทัดภาษาไทย

### 3. Metadata สมบูรณ์
- 📝 Title, Author, Description
- 🔖 UUID สำหรับ identification
- 🌏 Language: Thai (th)
- 📅 Modified date
