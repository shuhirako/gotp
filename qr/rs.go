package qr

// Reed-Solomon error correction over GF(2^8) with the QR code polynomial
// x^8 + x^4 + x^3 + x^2 + 1 (0x11D).

// gfMul multiplies two field elements.
func gfMul(x, y byte) byte {
	z := 0
	for i := 7; i >= 0; i-- {
		z = (z << 1) ^ ((z >> 7) * 0x11D)
		z ^= int((y>>i)&1) * int(x)
	}
	return byte(z)
}

// rsDivisor returns the generator polynomial of the given degree:
// (x - a^0)(x - a^1)...(x - a^(degree-1)), where a = 2. Coefficients are
// stored from highest to lowest power, without the leading 1.
func rsDivisor(degree int) []byte {
	result := make([]byte, degree)
	result[degree-1] = 1 // start with the polynomial 1

	root := byte(1)
	for range degree {
		// Multiply the current product by (x - root).
		for j := range result {
			result[j] = gfMul(result[j], root)
			if j+1 < len(result) {
				result[j] ^= result[j+1]
			}
		}
		root = gfMul(root, 2)
	}
	return result
}

// rsRemainder returns the error correction codewords for data: the remainder
// of data * x^degree divided by the generator polynomial.
func rsRemainder(data, divisor []byte) []byte {
	result := make([]byte, len(divisor))
	for _, b := range data {
		factor := b ^ result[0]
		copy(result, result[1:])
		result[len(result)-1] = 0
		for i := range result {
			result[i] ^= gfMul(divisor[i], factor)
		}
	}
	return result
}
