package file

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/alex023/clock"

	"github.com/stratosnet/sds/framework/utils"
	"github.com/stratosnet/sds/pp/setting"
)

const (
	checkTmpFileInterval  = 86400 // in seconds, 1 day
	DEFAULT_EXP_THRESHOLD = 2     // 2 days (will delete if no visit since 2 days ago)
)

var (
	clearTmpFileClock = clock.NewClock()
	clearTmpFileJob   clock.Job
)

func StartClearTmpFileJob(ctx context.Context) {
	utils.Log("Starting ClearTmpFileJob......")
	clearTmpFileJob, _ = clearTmpFileClock.AddJobRepeat(time.Second*time.Duration(checkTmpFileInterval), 0, clearAllCaches(ctx))
}
func clearAllCaches(ctx context.Context) func() {
	return func() {
		clearTmpUploadedVideos(ctx)
		clearTmpSlices(ctx)
		clearTmpDownloadCaches(ctx)
		clearTmpDownloadVideo(ctx)
	}
}

func StopClearTmpFileJob() {
	if clearTmpFileJob != nil {
		utils.Log("Stopping ClearTmpFileJob......")
		clearTmpFileJob.Cancel()
	}
}

func clearTmpSlices(ctx context.Context) {
	baseDir := GetTmpFileFolderPath("")

	entries, err := os.ReadDir(baseDir)
	if err != nil {
		utils.DebugLog(baseDir, " does not exist or cannot be read")
		return
	}

	expThreshold := time.Duration(DEFAULT_EXP_THRESHOLD) * 24 * time.Hour

	for _, entry := range entries {
		if !entry.IsDir() || entry.Name() == "logs" {
			continue
		}
		subDir := filepath.Join(baseDir, entry.Name())
		totalFiles := 0
		oldFiles := 0

		_ = filepath.WalkDir(subDir, func(path string, d os.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return nil
			}
			totalFiles++
			info, err := d.Info()
			if err != nil {
				return nil
			}
			at := accessTime(info)
			if time.Since(time.Unix(at.Sec, at.Nsec)) > expThreshold {
				oldFiles++
			}
			return nil
		})

		if totalFiles > 0 && oldFiles == totalFiles {
			_ = os.RemoveAll(subDir)
		}
	}
}

func clearTmpUploadedVideos(ctx context.Context) {
	baseDir := GetTmpFileFolderPath(TMP_FOLDER_VIDEO)

	expThreshold := time.Duration(DEFAULT_EXP_THRESHOLD) * 24 * time.Hour

	_ = filepath.WalkDir(baseDir, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return nil
		}
		at := accessTime(info)
		if time.Since(time.Unix(at.Sec, at.Nsec)) > expThreshold {
			os.Remove(path)
		}
		return nil
	})
}

func ageCache(cacheFolder string, expiration time.Duration, folderCheck, fileCheck func(name string) bool) {
	folders, err := os.ReadDir(cacheFolder)
	if err != nil {
		return
	}

	var folderToRm sync.Map
	for _, folder := range folders {
		if folder.IsDir() && folderCheck(folder.Name()) {
			folderpath := filepath.Join(cacheFolder, folder.Name())
			files, err := os.ReadDir(folderpath)
			if err != nil {
				utils.DebugLog("AgeCache: failed reading file folder in tmp:", err.Error())
				return
			}
			for _, file := range files {
				if !file.IsDir() && fileCheck(file.Name()) {
					filepath := filepath.Join(folderpath, file.Name())
					stat, err := os.Stat(filepath)
					if err != nil {
						utils.DebugLog("AgeCache: failed get file stat:", err.Error())
						return
					}

					at := accessTime(stat)
					if time.Since(time.Unix(at.Sec, at.Nsec)) > expiration {
						folderToRm.Store(folderpath, true)
					}
				}
			}
		}
	}
	folderToRm.Range(func(k, v any) bool {
		fp := k.(string)
		utils.DebugLog("AgeCache: clearing ", filepath.Base(fp))
		err = os.RemoveAll(fp)
		if err != nil {
			utils.DebugLog("Failed clearing AgeCache:", filepath.Base(fp), ", ", err.Error())
		}
		return true
	})
}

func clearTmpDownloadCaches(ctx context.Context) {
	ageCache(GetTmpDownloadPath(), DEFAULT_EXP_THRESHOLD*time.Hour*24,
		func(folderName string) bool { return folderName != "videos" },
		func(fileName string) bool { return strings.HasSuffix(fileName, ".tmp") })
}

func clearTmpDownloadVideo(ctx context.Context) {
	ageCache(filepath.Join(GetTmpDownloadPath(), setting.VideoPath), DEFAULT_EXP_THRESHOLD*time.Hour*24,
		func(string) bool { return true },
		func(string) bool { return true })
}
