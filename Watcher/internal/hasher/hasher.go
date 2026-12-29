package hasher

import (
	"encoding/hex"
	"io"
	"os"
	"time"

	"github.com/WeatherGod3218/storem-cloud-watcher/internal/logging"
	"github.com/zeebo/xxh3"
)

func HashFile(path string) (string, error) {
	logging.Logger.Infof("STARTING HASH ON FILE %s", path)
	start := time.Now().Unix()

	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()

	h := xxh3.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	sum := h.Sum128().Bytes()

	logging.Logger.Infof("COMPLETED IN %d", time.Now().Unix()-start)

	hashString := hex.EncodeToString(sum[:])
	return hashString, nil
}
