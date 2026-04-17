#!/usr/bin/env python3
"""Convert Thai PDF to DOCX.
Usage: python3 pdf2docx.py <input.pdf> [output.docx]"""

import sys
import os
import re
import fitz  # PyMuPDF
from docx import Document
from docx.shared import Pt, Inches
from docx.enum.text import WD_ALIGN_PARAGRAPH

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


def convert_pdf_to_docx(pdf_path: str, docx_path: str = None):
    """Convert PDF to DOCX."""
    
    # Validate input
    if not os.path.exists(pdf_path):
        print(f"Error: File not found: {pdf_path}")
        sys.exit(1)
    
    # Generate output path if not provided
    if docx_path is None:
        docx_path = os.path.splitext(pdf_path)[0] + '.docx'
    
    # Get book name from filename
    book_name = os.path.splitext(os.path.basename(pdf_path))[0]
    
    print(f"Converting: {pdf_path}")
    print(f"Output: {docx_path}")
    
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
    
    # --- Step 3: Create DOCX ---
    print("\nCreating DOCX...")
    document = Document()
    
    # Set document margins
    sections = document.sections
    for section in sections:
        section.top_margin = Inches(1)
        section.bottom_margin = Inches(1)
        section.left_margin = Inches(1)
        section.right_margin = Inches(1)
    
    # Add title
    title_paragraph = document.add_heading(book_name, level=0)
    title_paragraph.alignment = WD_ALIGN_PARAGRAPH.CENTER
    
    # Add chapters
    for i, (title, body) in enumerate(chapters):
        # Add chapter heading
        heading = document.add_heading(title, level=1)
        heading.alignment = WD_ALIGN_PARAGRAPH.CENTER
        
        # Add chapter content
        for line in body.split("\n"):
            line = line.strip()
            if line:
                p = document.add_paragraph(line)
                # Set Thai font formatting
                p_format = p.paragraph_format
                p_format.line_spacing = 1.5
                p_format.first_line_indent = Inches(0.5)
                p_format.alignment = WD_ALIGN_PARAGRAPH.JUSTIFY
                
                # Set font
                for run in p.runs:
                    run.font.name = 'Angsana New'
                    run.font.size = Pt(16)
        
        # Add page break after each chapter (except last)
        if i < len(chapters) - 1:
            document.add_page_break()
        
        if (i + 1) % 50 == 0:
            print(f"  ...processed {i+1}/{len(chapters)} chapters")
    
    # Save document
    print(f"\nWriting DOCX to {docx_path}...")
    document.save(docx_path)
    print("Done!")
    print(f"\nSuccessfully created: {docx_path}")


if __name__ == "__main__":
    if len(sys.argv) < 2:
        print("Usage: python3 pdf2docx.py <input.pdf> [output.docx]")
        print("\nExample:")
        print("  python3 pdf2docx.py petch.pdf")
        print("  python3 pdf2docx.py petch.pdf mybook.docx")
        sys.exit(1)
    
    pdf_file = sys.argv[1]
    docx_file = sys.argv[2] if len(sys.argv) > 2 else None
    
    convert_pdf_to_docx(pdf_file, docx_file)
