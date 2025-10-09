package back_end

import (
	"crypto/sha256"
	"fmt"
	"io"
	"os"
)

// CheckBannersIntegrity returns nil if all banner files are intact,
// or an error describing which file has been modified.
func CheckBannersIntegrity() bool {
	files := []struct {
		name string
		hash string
	}{
		{"banners/standard.txt", "56d0071a1d7439793953dae6ab3086e1ba4f2947028bc3d6ac4ec475956dff62"},   // replace with actual hash
		{"banners/shadow.txt", "eb4b49a4abe7496fe728829d37a453c4148bac6f5ce771b181fd46407fb35077"},       // replace with actual hash
		{"banners/thinkertoy.txt", "242fdef5fad0fe9302bad1e38f0af4b0f83d086e49a4a99cdf0e765785640666"}, // replace with actual hash
	}

	for _, f := range files {
		file, err := os.Open(f.name)
		if err != nil {
			return true
		}

		hash := sha256.New()
		if _, err := io.Copy(hash, file); err != nil {
			file.Close()
			return true
		}
		file.Close()

		calculatedHash := fmt.Sprintf("%x", hash.Sum(nil))
		if calculatedHash != f.hash {
			return true
		}
	}

	return false
}
