package main

import "math/rand"

const letters = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

func RandomString(n int) string {
	result := make([]byte, n)
	for i := range result {
		num := rand.Int31n(int32(len(letters)))
		result[i] = letters[num]
	}
	return string(result)
}
