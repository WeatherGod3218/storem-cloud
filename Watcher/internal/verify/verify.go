package verify

import (
	"path/filepath"
	"strings"
	"sync"

	"github.com/WeatherGod3218/storem-cloud-watcher/internal/database"
	"github.com/WeatherGod3218/storem-cloud-watcher/internal/logging"
	"github.com/WeatherGod3218/storem-cloud-watcher/internal/models"
	"github.com/WeatherGod3218/storem-cloud-watcher/internal/upload"
	"github.com/sirupsen/logrus"
	"golang.org/x/sync/errgroup"
)

var filesToVerify map[string]string = make(map[string]string)
var mutex sync.Mutex = sync.Mutex{}

const MINIMUM_VIDEO_LENGTH = 5

func AddFileToVerifyList(config models.Config, file string, baseDir string) {
	mutex.Lock()
	defer mutex.Unlock()

	if !config.IncludeDirectoryPath {
		file = strings.TrimPrefix(file, baseDir)
		file = strings.TrimPrefix(file, string(filepath.Separator))
	}
	filesToVerify[filepath.ToSlash(file)] = baseDir
}

func GetAllFilesToVerify(config models.Config) []string {
	retList := make([]string, 0, len(filesToVerify))
	for file, _ := range filesToVerify {
		// name, err := upload.RemoteName(config, file, baseDir)
		// if err != nil {
		// 	logging.Logger.Warnf("skipping %q: %v", file, err)
		// 	continue
		// }
		retList = append(retList, file)
	}
	return retList
}

func GetBaseDirFromFile(file string) string {
	return filesToVerify[filepath.ToSlash(file)]
}

func ValidateFilesForBackup(credentials models.Credentials, config models.Config) error {
	mutex.Lock()
	defer mutex.Unlock()

	fileList := GetAllFilesToVerify(config)

	savedFiles, err := database.GetAllFilenames()
	if err != nil {
		return err
	}

	var wg errgroup.Group
	wg.SetLimit(upload.MAX_VIDEO_UPLOADS)

	if len(fileList) > 0 {
		logging.Logger.Infof("%d Files total, %d Files saved. %d to upload", len(fileList), len(savedFiles), len(fileList)-len(savedFiles))

		for _, filename := range fileList {
			_, ok := savedFiles[filename]
			if ok {
				continue
			}

			wg.Go(func() error {
				err = upload.UploadVideo(config, filename, GetBaseDirFromFile(filename))
				if err != nil {
					logging.Logger.WithFields(logrus.Fields{"module": "verify", "method": "ValidateFilesForBackup", "error": err}).Warn("Failure backing up video!")
				}
				return err
			})
		}

		if err := wg.Wait(); err != nil {
			return err
		}
	} else {
		logging.Logger.Info("No files to upload!")
	}

	// if len(fileList) > 0 {
	// 	logging.Logger.Infof("Found %d files to upload, against %d saved locally", len(fileList), len(savedFiles))

	// 	for _, file := range fileList {
	// 		_, ok := savedFiles[file]
	// 		if ok {
	// 			continue
	// 		}

	// 		wg.Go(func() error {
	// 			err := upload.UploadVideo(config, file, GetBaseDirFromFile(file))
	// 			if err != nil {
	// 				logging.Logger.WithFields(logrus.Fields{"module": "verify", "method": "ValidateFilesForBackup", "error": err}).Warn("Failure backing up video!")
	// 			}
	// 			return err
	// 		})
	// 	}

	// 	if err := wg.Wait(); err != nil {
	// 		return err
	// 	}
	// } else {
	// 	logging.Logger.Info("No files to upload!")
	// }
	return nil
}
