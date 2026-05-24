package main

import (
	"fmt"

	script "github.com/ThamizhLearner/Thamizh"
)

func main() {
	s := script.MustLetterSeqFrom("தமிழ்")
	fmt.Println(s)
	fmt.Println(script.SyllabifiedUStr(s, "-"))

	fmt.Println()

	s = script.MustLetterSeqFrom("தமிழிலக்கணம்")
	fmt.Println(s)
	fmt.Println(script.SyllabifiedUStr(s, "-"))

	fmt.Println()

	s = script.MustLetterSeqFrom("காரணமென்னவென்றால்")
	fmt.Println(s)
	fmt.Println(script.SyllabifiedUStr(s, "-"))

	fmt.Println()

	s = script.MustLetterSeqFrom("ஒட்டுமொத்தமாகப்பார்த்துக்கொண்டிருந்தாள்")
	fmt.Println(s)
	fmt.Println(script.SyllabifiedUStr(s, "-"))
}
