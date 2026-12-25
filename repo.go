package main

import (
	"archive/tar"
	"github.com/klauspost/compress/gzip"
	"github.com/klauspost/compress/zstd"
	"io"
	"os"
	"bufio"
	"path/filepath"
	"strings"
	"strconv"
	"fmt"
	"time"
	"slices"
	"bytes"
)

const PACMAN_SYNC_LOCATION  = "/var/lib/pacman/sync/"
const PACMAN_LOCAL_LOCATION = "/var/lib/pacman/local/"

type Package struct {
	Repo string
	Name string
	Version string
	Desc string
	Groups string
	BuildDate time.Time
}

type QueryResult struct {
	exact []Package
	name  []Package
	desc  []Package
}

func PrintPackages(pkgs []Package, max_entries int, sort_method string) {
	switch sort_method {
	case "none":
		break
	case "name":
		slices.SortFunc(pkgs, func(a, b Package) int {
			return strings.Compare(a.Name, b.Name)
		})
	case "date":
		slices.SortFunc(pkgs, func(a, b Package) int {
			return b.BuildDate.Compare(a.BuildDate)
		})		
	}

	if max_entries != 0 {
		pkgs = pkgs[:min(len(pkgs),max_entries)]
	}

	repo_len    := 0
	name_len    := 0
	groups_len  := 0
	version_len := 0
	desc_len    := 0

	for _, pkg := range pkgs {
		repo_len    = max(repo_len,    len(pkg.Repo)   )
		name_len    = max(name_len,    len(pkg.Name)   )
		if pkg.Groups != "" {
			groups_len  = max(groups_len,  (len(pkg.Groups)+4))
		}
		version_len = max(version_len, len(pkg.Version))
		desc_len    = max(desc_len,    len(pkg.Desc)   )
	}

	const (
		MAGENTA = "\033[35m"
		WHITE   = "\033[97m"
		GREEN   = "\033[32m"
		BLUE    = "\033[34m"
		RESET   = "\033[0m"
	)

	for _, pkg := range pkgs {
		groups_txt := ""
		if pkg.Groups != "" {
			groups_txt = "(" + pkg.Groups + ")"
		}
	
		fmt.Printf(
			//   REPO    NAME    GROUP VER     DESC  DATE
			"  %s%-*s  %s%-*s  %s%-*s%s%-*s  %s%-*s  (%s)\n",
			MAGENTA, repo_len,    pkg.Repo,
			WHITE,   name_len,    pkg.Name,
			BLUE,    groups_len,  groups_txt,
			GREEN,   version_len, pkg.Version,
			RESET,   desc_len,    pkg.Desc,
			pkg.BuildDate.Format(time.DateOnly),
		)
	}
}

func (qr *QueryResult) Print(max_entries int, sort_method string) {
	fmt.Println("EXACT MATCHES:")
	PrintPackages(qr.exact, max_entries, sort_method)

	fmt.Println("NAME MATCHES:")
	PrintPackages(qr.name, max_entries, sort_method)

	fmt.Println("DESCRIPTION MATCHES:")
	PrintPackages(qr.desc, max_entries, sort_method)
}

func NewQueryResult() *QueryResult {
	qr := QueryResult{}

	qr.exact = make([]Package, 0)
	qr.name  = make([]Package, 0)
	qr.desc  = make([]Package, 0)

	return &qr
}

func ParseDesc(r io.Reader) (*Package, error) {
    pkg := Package{}
    scanner := bufio.NewScanner(r)

    for scanner.Scan() {
        line := scanner.Bytes()

		// definitely not a header
		if len(line) < 6 || line[0] != '%' { continue }
		
		if bytes.Equal(line, []byte("%NAME%")) {
			scanner.Scan()
			pkg.Name = strings.TrimSpace(scanner.Text())
		} else if bytes.Equal(line, []byte("%VERSION%")) {
			scanner.Scan()
			pkg.Version = strings.TrimSpace(scanner.Text())
		} else if bytes.Equal(line, []byte("%DESC%")) {
			scanner.Scan()
			pkg.Desc = strings.TrimSpace(scanner.Text())
		} else if bytes.Equal(line, []byte("%GROUPS%")) {
			scanner.Scan()
			pkg.Groups = strings.TrimSpace(scanner.Text())
		} else if bytes.Equal(line, []byte("%BUILDDATE%")) {
			scanner.Scan()

			unix_time, err := strconv.ParseInt(strings.TrimSpace(scanner.Text()), 10, 64)
			if err != nil {
				return nil, err
			}
			pkg.BuildDate = time.Unix(unix_time, 0)
		}
    }

    return &pkg, scanner.Err()
}

func Decompress(r io.Reader) (io.ReadCloser, error) {
    br := bufio.NewReader(r)

    magic, err := br.Peek(4)
    if err != nil {
        return nil, fmt.Errorf("reading compression header: %w", err)
    }

    // gzip: 1f 8b
    if magic[0] == 0x1f && magic[1] == 0x8b {
        return gzip.NewReader(br)
    }

    // zstd: 28 b5 2f fd
    if magic[0] == 0x28 &&
        magic[1] == 0xb5 &&
        magic[2] == 0x2f &&
        magic[3] == 0xfd {

        zstd_reader, err := zstd.NewReader(br)
        if err != nil {
        	return nil, err
        }
        
        return zstd_reader.IOReadCloser(), nil
    }

    return nil, fmt.Errorf("unsupported compression format: %x", magic)
}

func SearchRepo(path, query string, done chan bool, exact,name,desc chan Package) {
	defer (func() { done <- true })() 
	repo_name := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))

    f, err := os.Open(path)
    if err != nil {
        return
    }
    defer f.Close()

    stream, err := Decompress(f)
    if err != nil {
        return
    }
    defer stream.Close()

    tr := tar.NewReader(stream)

    for {
        hdr, err := tr.Next()

        if err == io.EOF {
            break
        }
        if err != nil {
            return
        }

        if hdr.Typeflag != tar.TypeReg ||
            !strings.HasSuffix(hdr.Name, "/desc") {
            continue
        }

        pkg, err := ParseDesc(tr)
        if err != nil {
            return
        }

        pkg.Repo = repo_name

        if pkg.Name == query {
        	exact <- *pkg
        } else if strings.Contains(pkg.Name, query) {
        	name <- *pkg
        } else if strings.Contains(strings.ToLower(pkg.Desc), query) {
        	desc <- *pkg
        }
    }

    return
}

func Search(query string) (*QueryResult, error) {
	qr := NewQueryResult()
	
	dir_entries, err := os.ReadDir(PACMAN_SYNC_LOCATION)
	if err != nil {
		return nil, err
	}
	
	done  := make(chan bool)
	exact := make(chan Package, 16)
	name  := make(chan Package, 64)
	desc  := make(chan Package, 64)

	routines_left := 0
	
	for _, entry := range dir_entries {
		if entry.IsDir() {continue}

		entry_name := entry.Name()
		if !strings.HasSuffix(entry_name, ".db") {continue}

		routines_left++
		go SearchRepo(PACMAN_SYNC_LOCATION + entry_name, query, done, exact, name, desc)
	}

	var e_pkg, n_pkg, d_pkg Package
	for routines_left > 0 {
		select {
		case e_pkg = <-exact:
			qr.exact = append(qr.exact, e_pkg)
		case n_pkg = <-name:
			qr.name = append(qr.name, n_pkg)
		case d_pkg = <-desc:
			qr.desc = append(qr.desc, d_pkg)
		case <-done:
			routines_left--
		}
	}

	return qr, nil
}
