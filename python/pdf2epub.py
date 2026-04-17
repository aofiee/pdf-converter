#!/usr/bin/env python3
"""Convert Thai PDF to EPUB for Kindle.
Usage: python3 pdf2epub.py <input.pdf> [output.epub]"""

import sys
import os
import re
import fitz  # PyMuPDF
from ebooklib import epub

# Thai PUA → standard Unicode mapping
THAI_PUA_MAP = {
    "\uf701": "\u0e34", "\uf702": "\u0e35", "\uf703": "\u0e36",
    "\uf704": "\u0e37", "\uf705": "\u0e48", "\uf706": "\u0e49",
    "\uf707": "\u0e4a", "\uf708": "\u0e4b", "\uf709": "\u0e4c",
    "\uf70a": "\u0e48", "\uf70b": "\u0e49", "\uf70c": "\u0e4a",
    "\uf70d": "\u0e4b", "\uf70e": "\u0e4c", "\uf70f": "\u0e0d",
    "\uf710": "\u0e31", "\uf711": "",       "\uf712": "\u0e47",
    "\uf713": "\u0e48", "\uf714": "\u0e49", "\uf715": "\u0e49",
    "\uf716": "\u0e4a", "\uf71b": "",       "\uf71d": "\u0e2c",
}
PUA_TRANS = str.maketrans({ord(k): v for k, v in THAI_PUA_MAP.items()})

THAI_CONSONANT = r'[\u0e01-\u0e2e]'


def fix_thai_text(text: str) -> str:
    """Fix PUA characters and normalize Thai text."""
    text = text.translate(PUA_TRANS)
    text = text.replace("\u0e4d\u0e32", "\u0e33")  # ํา → ำ
    text = re.sub(rf'({THAI_CONSONANT}) า', r'\1ำ', text)  # broken ำ
    return text


def convert_pdf_to_epub(pdf_path: str, epub_path: str = None):
    """Convert PDF to EPUB."""
    
    # Validate input
    if not os.path.exists(pdf_path):
        print(f"Error: File not found: {pdf_path}")
        sys.exit(1)
    
    # Generate output path if not provided
    if epub_path is None:
        epub_path = os.path.splitext(pdf_path)[0] + '.epub'
    
    # Get book name from filename
    book_name = os.path.splitext(os.path.basename(pdf_path))[0]
    
    print(f"Converting: {pdf_path}")
    print(f"Output: {epub_path}")
    
    # --- Step 1: Extract all text from PDF ---
    print("\nExtracting text from PDF...")
    doc = fitz.open(pdf_path)
    total_pages = doc.page_count
    print(f"Total pages: {total_pages}")
    
    full_text = []
    for i in range(total_pages):
        page = doc[i]
        text = page.get_text("text")
        if text.strip():
            full_text.append(fix_thai_text(text))
        if (i + 1) % 100 == 0:
            print(f"  ...processed {i+1}/{total_pages} pages")
    
    doc.close()
    print(f"Extracted text from {total_pages} pages.")
    
    all_text = "\n".join(full_text)
    
    # Verify PUA cleanup
    remaining_pua = set()
    for ch in all_text:
        if 0xF700 <= ord(ch) <= 0xF7FF:
            remaining_pua.add(f"U+{ord(ch):04X}")
    if remaining_pua:
        print(f"WARNING: Remaining PUA characters: {remaining_pua}")
    else:
        print("All PUA characters successfully mapped.")
    
    # --- Step 2: Split into chapters ---
    # Try common Thai chapter patterns
    chapter_pattern = re.compile(
        r'^((?:บทที่|ตอนที่|ภาคที่|อารัมภบท)\s*(?:\d+)?(?:\s*[–\-])?.*)$',
        re.MULTILINE
    )
    
    splits = list(chapter_pattern.finditer(all_text))
    print(f"Found {len(splits)} chapters.")
    
    chapters = []
    
    # Add intro (text before first chapter)
    if splits and splits[0].start() > 100:
        intro_text = all_text[:splits[0].start()].strip()
        if intro_text:
            chapters.append(("บทนำ", intro_text))
    
    for idx, match in enumerate(splits):
        title = match.group(1).strip()
        start = match.end()
        end = splits[idx + 1].start() if idx + 1 < len(splits) else len(all_text)
        body = all_text[start:end].strip()
        chapters.append((title, body))
    
    # If no chapters found, create single chapter
    if not chapters:
        print("No chapter pattern detected. Creating single chapter.")
        chapters.append(("เนื้อหาทั้งหมด", all_text))
    
    print(f"Total chapters (including intro): {len(chapters)}")
    
    # --- Step 3: Create EPUB ---
    print("\nCreating EPUB...")
    book = epub.EpubBook()
    
    book.set_identifier(f"{book_name}-epub")
    book.set_title(book_name)
    book.set_language("th")
    
    # CSS for Thai text on Kindle
    style = epub.EpubItem(
        uid="style",
        file_name="style/default.css",
        media_type="text/css",
        content="""
body {
    font-family: serif;
    line-height: 1.8;
    text-align: justify;
    margin: 1em;
}
h1 {
    text-align: center;
    font-size: 1.4em;
    margin: 1.5em 0 1em 0;
    line-height: 1.4;
}
p {
    text-indent: 2em;
    margin: 0.4em 0;
}
""".encode("utf-8"),
    )
    book.add_item(style)
    
    spine = ["nav"]
    toc = []
    
    for i, (title, body) in enumerate(chapters):
        ch = epub.EpubHtml(
            title=title,
            file_name=f"chapter_{i:04d}.xhtml",
            lang="th",
        )
        ch.add_item(style)
    
        paragraphs = []
        for line in body.split("\n"):
            line = line.strip()
            if line:
                line = line.replace("&", "&amp;").replace("<", "&lt;").replace(">", "&gt;")
                paragraphs.append(f"<p>{line}</p>")
    
        html_body = "\n".join(paragraphs)
        escaped_title = title.replace("&", "&amp;").replace("<", "&lt;").replace(">", "&gt;")
    
        ch.content = f"""<?xml version="1.0" encoding="utf-8"?>
<!DOCTYPE html>
<html xmlns="http://www.w3.org/1999/xhtml" xml:lang="th" lang="th">
<head>
    <meta charset="utf-8"/>
    <title>{escaped_title}</title>
    <link rel="stylesheet" type="text/css" href="style/default.css"/>
</head>
<body>
    <h1>{escaped_title}</h1>
    {html_body}
</body>
</html>""".encode("utf-8")
    
        book.add_item(ch)
        spine.append(ch)
        toc.append(ch)
    
        if (i + 1) % 50 == 0:
            print(f"  ...built {i+1}/{len(chapters)} chapters")
    
    book.toc = toc
    book.spine = spine
    book.add_item(epub.EpubNcx())
    book.add_item(epub.EpubNav())
    
    print(f"\nWriting EPUB to {epub_path}...")
    epub.write_epub(epub_path, book, {})
    print("Done!")
    print(f"\nSuccessfully created: {epub_path}")


if __name__ == "__main__":
    if len(sys.argv) < 2:
        print("Usage: python3 pdf2epub.py <input.pdf> [output.epub]")
        print("\nExample:")
        print("  python3 pdf2epub.py petch.pdf")
        print("  python3 pdf2epub.py petch.pdf mybook.epub")
        sys.exit(1)
    
    pdf_file = sys.argv[1]
    epub_file = sys.argv[2] if len(sys.argv) > 2 else None
    
    convert_pdf_to_epub(pdf_file, epub_file)
