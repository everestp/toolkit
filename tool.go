package toolkit

import "crypto/rand"

const  randomStringSource = "abcdefghijklmnopqrstuABCEDEFGHIJKLMNOPQRSTZ01234566789088*$**#)@(@*())"

//Tool is the type use to instatiate this module. Any value of this type will have acces all the method to the receiver *Tool
type Tool struct {}

// Randomstring return a string of random character of length n, using randomStringSource
// as the source  form the string

func(t *Tool) RandomString(n int) string{
	s ,r :=make([]rune , n),[]rune(randomStringSource)
	for i :=range s{
		p , _ :=rand.Prime(rand.Reader, len(r))
		x , y:=p.Uint64(), uint64(len(r))
		s[i]=r[x%y]
	}
	return  string(s)
}
