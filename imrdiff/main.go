package main

import (
	"bytes"
	"fmt"
	"os"
	"syscall"

	"github.com/spf13/pflag"
)

const window int64 = 64 << 10

type span struct{ start, end int64 }

// The first ranges are the samples. The remaining ranges fill their gaps.
func ranges(size int64) (samples, gaps []span) {
	if size <= 3*window {
		return []span{{0, size}}, nil
	}
	middle := (size - window) / 2
	tail := size - window
	return []span{{0, window}, {middle, middle + window}, {tail, size}},
		[]span{{window, middle}, {middle + window, tail}}
}

type input struct {
	*os.File
	info os.FileInfo
}

func openInput(path string) (*input, error) {
	// Opening a FIFO must not block before we can check its file type.
	f, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		return nil, err
	}
	info, err := f.Stat()
	if err != nil {
		f.Close()
		return nil, err
	}
	if !info.Mode().IsRegular() {
		f.Close()
		return nil, fmt.Errorf("%q is not a regular file", path)
	}
	return &input{f, info}, nil
}

func (f *input) checkUnchanged() error {
	now, err := os.Stat(f.Name())
	if err != nil {
		return err
	}
	if !os.SameFile(f.info, now) || f.info.Size() != now.Size() || !f.info.ModTime().Equal(now.ModTime()) {
		return fmt.Errorf("%q changed during comparison", f.Name())
	}
	return nil
}

func compare(left, right *input, regions []span) (bool, error) {
	var a, b [64 << 10]byte
	for _, region := range regions {
		for pos := region.start; pos < region.end; {
			n := min(int64(len(a)), region.end-pos)
			if _, err := left.ReadAt(a[:n], pos); err != nil {
				return false, fmt.Errorf("reading %q at %d: %w", left.Name(), pos, err)
			}
			if _, err := right.ReadAt(b[:n], pos); err != nil {
				return false, fmt.Errorf("reading %q at %d: %w", right.Name(), pos, err)
			}
			if !bytes.Equal(a[:n], b[:n]) {
				return false, nil
			}
			pos += n
		}
	}
	return true, nil
}

func run(args []string) (int, error) {
	flags := pflag.NewFlagSet("imrdiff", pflag.ContinueOnError)
	removeLeft := flags.Bool("rml", false, "remove LEFT after verifying full equality")
	removeRight := flags.Bool("rmr", false, "remove RIGHT after verifying full equality")
	help := flags.BoolP("help", "h", false, "show help")
	if err := flags.Parse(args); err != nil {
		return 2, err
	}
	if *help {
		fmt.Println("Usage: imrdiff [--rml | --rmr] LEFT RIGHT")
		fmt.Printf("Compare sizes, then the first, middle and last %d KiB (all bytes up to %d KiB).\n", window/1024, 3*window/1024)
		fmt.Println("Exit status: 0 match (possibly sampled), 1 different, 2 error.")
		fmt.Print(flags.FlagUsages())
		return 0, nil
	}
	if flags.NArg() != 2 || (*removeLeft && *removeRight) {
		return 2, fmt.Errorf("usage: imrdiff [--rml | --rmr] LEFT RIGHT")
	}

	left, err := openInput(flags.Arg(0))
	if err != nil {
		return 2, err
	}
	defer left.Close()
	right, err := openInput(flags.Arg(1))
	if err != nil {
		return 2, err
	}
	defer right.Close()
	if left.info.Size() != right.info.Size() {
		fmt.Println("different (size)")
		return 1, nil
	}
	remove := *removeLeft || *removeRight
	if remove && os.SameFile(left.info, right.info) {
		return 2, fmt.Errorf("both paths refer to the same file")
	}
	samples, gaps := ranges(left.info.Size())
	regions := samples
	if remove {
		regions = append(regions, gaps...)
	}
	match, err := compare(left, right, regions)
	if err != nil {
		return 2, err
	}
	if !match {
		fmt.Println("different (content)")
		return 1, nil
	}
	for _, f := range []*input{left, right} {
		if err := f.checkUnchanged(); err != nil {
			return 2, err
		}
	}
	if remove {
		target := left.Name()
		if *removeRight {
			target = right.Name()
		}
		if err := os.Remove(target); err != nil {
			return 2, err
		}
		fmt.Printf("identical (removed %q)\n", target)
	} else if len(gaps) > 0 {
		fmt.Printf("sample match (%d KiB checked per file)\n", 3*window/1024)
	} else {
		fmt.Println("identical")
	}
	return 0, nil
}

func main() {
	code, err := run(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, "imrdiff:", err)
	}
	os.Exit(code)
}
