package main

import (
	"fmt"

	script "github.com/ThamizhLearner/Thamizh"
)

func main() {
	testSubstitution()
	testAppend()
	testTrim()
}

func testSubstitution() {
	s := script.MustLetterSeqFrom("மரங்கள்")

	// Substitution rule definition
	matchTrim := script.MustLetterSeqFrom("ங்கள்")
	substitute := script.MustLetterSeqFrom("ம்")

	s2, ok := script.SuffixTrimmed(s, matchTrim)
	if !ok {
		fmt.Println("Trim match not found")
		return
	}

	s3 := script.SuffixAppended(s2, substitute)
	fmt.Printf("Result: %s => %s\n", s, s3)
}

func testAppend() {
	s := script.MustLetterSeqFrom("தமிழ்")
	s2 := script.MustLetterSeqFrom("இலக்கணம்")

	fmt.Printf("%s + %s = %s\n", s, s2, s.Appended(s2))
}

func testTrim() {
	s := script.MustLetterSeqFrom("தமிழிலக்கணம்")
	trim := script.MustLetterSeqFrom("இலக்கணம்")

	t, ok := script.VSuffixTrimmed(s, trim)
	if !ok {
		fmt.Println("Trim match not found")
		return
	}
	fmt.Printf("%s - %s = %s\n", s, trim, t)
}
