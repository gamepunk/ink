package ebook

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
	"strings"
)

// EPUB2Kepub converts an EPUB file to KEPUB format for Kobo devices.
func EPUB2Kepub(in, out string) error {
	r, err := zip.OpenReader(in)
	if err != nil {
		return fmt.Errorf("cannot open %s: %w", in, err)
	}
	defer r.Close()

	w, err := os.Create(out)
	if err != nil {
		return fmt.Errorf("cannot create %s: %w", out, err)
	}
	defer w.Close()

	zw := zip.NewWriter(w)
	defer zw.Close()

	for _, f := range r.File {
		hdr := f.FileHeader
		rc, err := f.Open()
		if err != nil {
			return fmt.Errorf("reading %s: %w", f.Name, err)
		}
		data, err := io.ReadAll(rc)
		rc.Close()
		if err != nil {
			return fmt.Errorf("reading %s: %w", f.Name, err)
		}

		if strings.HasSuffix(f.Name, ".html") || strings.HasSuffix(f.Name, ".xhtml") || strings.HasSuffix(f.Name, ".htm") {
			data = []byte(AddKoboSpan(string(data)))
		}

		fw, err := zw.CreateHeader(&hdr)
		if err != nil {
			return fmt.Errorf("creating %s: %w", f.Name, err)
		}
		if _, err := fw.Write(data); err != nil {
			return fmt.Errorf("writing %s: %w", f.Name, err)
		}
	}
	return nil
}

// AddKoboSpan wraps text in Kobo-specific spans for enhanced typesetting.
func AddKoboSpan(html string) string {
	html = strings.ReplaceAll(html, "<body>", "<body>\n<meta name=\"Kobo.KoboSpan\" content=\"true\"/>")
	html = strings.ReplaceAll(html, "</p>", "</span></p>")
	html = strings.ReplaceAll(html, "<p>", "<p><span class=\"koboSpan\" id=\"kobo.1.1\">")
	return html
}

// CBZ2Epub converts a CBZ (ZIP of images) to a basic EPUB.
func CBZ2Epub(in, out string) error {
	r, err := zip.OpenReader(in)
	if err != nil {
		return fmt.Errorf("cannot open %s: %w", in, err)
	}
	defer r.Close()

	w, err := os.Create(out)
	if err != nil {
		return fmt.Errorf("cannot create %s: %w", out, err)
	}
	defer w.Close()

	zw := zip.NewWriter(w)
	defer zw.Close()

	// mimetype (must be first, uncompressed)
	mw, err := zw.CreateHeader(&zip.FileHeader{Name: "mimetype", Method: zip.Store})
	if err != nil {
		return err
	}
	if _, err := mw.Write([]byte("application/epub+zip")); err != nil {
		return err
	}

	// container.xml
	cw, err := zw.CreateHeader(&zip.FileHeader{Name: "META-INF/container.xml"})
	if err != nil {
		return err
	}
	if _, err := cw.Write([]byte(`<?xml version="1.0"?>
<container version="1.0" xmlns="urn:oasis:names:tc:opendocument:xmlns:container">
  <rootfiles><rootfile full-path="content.opf" media-type="application/oebps-package+xml"/></rootfiles>
</container>`)); err != nil {
		return err
	}

	// Collect and copy images
	var imgNames []string
	for _, f := range r.File {
		ln := strings.ToLower(f.Name)
		if strings.HasSuffix(ln, ".jpg") || strings.HasSuffix(ln, ".jpeg") || strings.HasSuffix(ln, ".png") {
			rc, err := f.Open()
			if err != nil {
				return err
			}
			data, err := io.ReadAll(rc)
			rc.Close()
			if err != nil {
				return err
			}
			hdr := f.FileHeader
			if i := strings.LastIndex(hdr.Name, "/"); i != -1 {
				hdr.Name = "images/" + hdr.Name[i+1:]
			} else {
				hdr.Name = "images/" + hdr.Name
			}
			imgNames = append(imgNames, hdr.Name)
			fw, err := zw.CreateHeader(&hdr)
			if err != nil {
				return err
			}
			if _, err := fw.Write(data); err != nil {
				return err
			}
		}
	}

	// content.opf
	opf := buildOPF(imgNames)
	ow, err := zw.CreateHeader(&zip.FileHeader{Name: "content.opf"})
	if err != nil {
		return err
	}
	if _, err := ow.Write([]byte(opf)); err != nil {
		return err
	}

	// toc.ncx
	ncx := buildNCX(imgNames)
	nw, err := zw.CreateHeader(&zip.FileHeader{Name: "toc.ncx"})
	if err != nil {
		return err
	}
	if _, err := nw.Write([]byte(ncx)); err != nil {
		return err
	}

	return nil
}

func buildOPF(imgNames []string) string {
	opf := `<?xml version="1.0" encoding="utf-8"?>
<package version="2.0" unique-identifier="bookid" xmlns="http://www.idpf.org/2007/opf">
<metadata xmlns:dc="http://purl.org/dc/elements/1.1/">
<dc:title>Converted Comic</dc:title>
<dc:creator>ink</dc:creator>
<dc:identifier id="bookid">ink-comic</dc:identifier>
<dc:language>en</dc:language>
<meta name="cover" content="cover"/>
</metadata>
<manifest>
<item id="ncx" href="toc.ncx" media-type="application/x-dtbncx+xml"/>
`
	for i, name := range imgNames {
		mt := "image/jpeg"
		if strings.HasSuffix(name, ".png") {
			mt = "image/png"
		}
		id := "img" + fmt.Sprint(i)
		if i == 0 {
			id = "cover"
		}
		opf += fmt.Sprintf(`<item id="%s" href="%s" media-type="%s"/>`+"\n", id, name, mt)
	}
	opf += `</manifest>
<spine toc="ncx">` + "\n"
	for i := range imgNames {
		opf += fmt.Sprintf(`<itemref idref="img%d"/>`+"\n", i)
	}
	opf += `</spine></package>`
	return opf
}

func buildNCX(imgNames []string) string {
	ncx := `<?xml version="1.0" encoding="utf-8"?>
<ncx version="2005-1" xmlns="http://www.daisy.org/z3986/2005/ncx/">
<head><meta name="dtb:uid" content="ink-comic"/></head>
<docTitle><text>Converted Comic</text></docTitle>
<navMap>` + "\n"
	for i := range imgNames {
		ncx += fmt.Sprintf(`<navPoint id="nav-%d"><navLabel><text>Page %d</text></navLabel><content src="%s"/></navPoint>`+"\n", i, i+1, imgNames[i])
	}
	ncx += `</navMap></ncx>`
	return ncx
}
