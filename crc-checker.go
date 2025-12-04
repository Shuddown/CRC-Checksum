package main

import (
	"fmt"
	"math/bits"
	"os"
	"strconv"
	"strings"
	"unicode"
)

const (
	BUF_SIZE = 1024
)

func removeWhiteSpace(s string) string {
	return strings.Map(
		func(r rune) rune {
			if unicode.IsSpace(r) {
				return -1
			}
			return r
		}, s)
}

func validatePoly(poly string) bool {
	const validRunes = "+^x0123456789"
	for _, r := range poly {
		if !strings.ContainsRune(validRunes, r) {
			return false
		}
	}
	return true
}

func validateTerm(term string) int {
	carrotCount := strings.Count(term, "^")
	xCount := strings.Count(term, "x")
	if xCount > 1 || carrotCount > 0 && carrotCount != xCount {
		fmt.Println("Improper number of x and ^")
		return -1
	}

	if xCount == 0 {
		number, _ := strconv.Atoi(term)
		if number != 1 {
			fmt.Println("Improper value for zero exponent")
			return -1
		}
		return 0
	}

	xIndex := strings.Index(term, "x")
	carrotIndex := strings.Index(term, "^")
	if carrotIndex != -1 && carrotIndex != xIndex+1 {
		fmt.Println("improper location of x and ^")
		return -1
	}

	if xIndex != 0 {
		coeff, _ := strconv.Atoi(term[:xIndex])
		if coeff != 1 {
			fmt.Println("Improper coefficient")
			return -1
		}
	}

	exponentStartIndex := max(xIndex, carrotIndex) + 1
	if exponentStartIndex == len(term) {
		if carrotCount != 0 {
			fmt.Println("^ must be used with an exponent value")
			return -1
		}
		return 1
	}
	exponent, _ := strconv.Atoi(term[exponentStartIndex:])
	return exponent
}

func check(e error) {
	if e != nil {
		panic(e)
	}
}

func polyToBinary(poly string) uint64 {
	const mask uint64 = 0x1
	var binaryRep uint64 = 0x0
	terms := strings.SplitSeq(poly, "+")
	for term := range terms {
		exponent := validateTerm(term)
		if exponent > 63 || exponent == -1 {
			fmt.Println("Exponent not correct")
			return 0x0
		}
		bit := mask << uint64(exponent)
		if binaryRep&bit != 0 {
			fmt.Printf("%b %b already has the value\n", binaryRep, bit)
			return 0x0
		}
		binaryRep |= bit
	}
	return binaryRep
}

func bitAtIndex(b byte, index int) uint64 {
	const mask byte = 0x1
	b >>= index
	if (b & mask) == 1 {
		return 1
	}
	return 0
}

func byteIndex(bitIndex int) int {
	return bitIndex / 8
}

func bitInByteIndex(bitIndex int) int {
	return bitIndex % 8
}

func crc(poly uint64, crcLength int, data []byte, byteCount int, rem uint64) uint64 {
	if byteCount == 0 {
		return rem
	}
	bitIndex := 0
	bitCount := byteCount * 8
	for true {
		for bits.Len64(rem) < crcLength {
			rem <<= 1
			rem &= bitAtIndex(data[byteIndex(bitIndex)], bitInByteIndex(bitIndex))
			bitIndex++
			if bitIndex >= bitCount {
				return rem
			}
		}
		rem ^= poly
	}
	return rem
}

func main() {
	if len(os.Args) != 3 {
		return
	}

	filepath := os.Args[1]
	f, err := os.Open(filepath)
	check(err)
	defer f.Close()

	poly := os.Args[2]
	poly = removeWhiteSpace(poly)
	if !validatePoly(poly) {
		fmt.Printf("Invalid Polynomial\n")
		return
	}
	polyBinary := polyToBinary(poly)
	fmt.Printf("Binary rep: %b\n", polyBinary)
	crcLength := bits.Len64(polyBinary)
	buffer := make([]byte, BUF_SIZE)
	n, err := f.Read(buffer)
	var rem uint64 = 0
	for err == nil {
		rem = crc(polyBinary, crcLength, buffer, n, rem)
		n, err = f.Read(buffer)
	}
	rem = crc(polyBinary, crcLength, make([]byte, crcLength), crcLength, rem)
	fmt.Printf("Binary crc: %b\n", rem)
}
