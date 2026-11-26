package archiver

import (
	"archive/tar"
	"archive/zip"
	"compress/flate"
	"compress/gzip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// CompressOptions 压缩选项
type CompressOptions struct {
	ArchivePath      string
	SourcePaths      []string
	Format           string // zip, tar.gz, tar.bz2
	CompressionLevel string // store, fast, default, best
}

// CompressArchive 创建新压缩包
func CompressArchive(opts CompressOptions) (*CompressResult, error) {
	start := time.Now()

	if len(opts.SourcePaths) == 0 {
		return nil, fmt.Errorf("未指定任何待压缩的文件或文件夹")
	}
	if opts.ArchivePath == "" {
		return nil, fmt.Errorf("未指定目标压缩包输出路径")
	}

	// 确保父目录存在
	parentDir := filepath.Dir(opts.ArchivePath)
	if err := os.MkdirAll(parentDir, 0755); err != nil {
		return nil, fmt.Errorf("创建输出目录失败: %w", err)
	}

	format := strings.ToLower(opts.Format)
	if format == "" {
		format = detectFormat(opts.ArchivePath)
		if format == "unknown" {
			format = "zip"
		}
	}

	var totalFiles int
	var originalSize int64
	var err error

	switch format {
	case "zip":
		totalFiles, originalSize, err = compressZip(opts)
	case "tar.gz", "tar":
		totalFiles, originalSize, err = compressTarGz(opts, format == "tar.gz")
	default:
		return nil, fmt.Errorf("暂不支持创建 %s 格式压缩包", format)
	}

	if err != nil {
		_ = os.Remove(opts.ArchivePath) // 发生错误时清理不完整文件
		return nil, err
	}

	fi, err := os.Stat(opts.ArchivePath)
	if err != nil {
		return nil, fmt.Errorf("读取生成压缩包大小失败: %w", err)
	}

	compressedSize := fi.Size()
	ratio := calculateRatio(compressedSize, originalSize)

	return &CompressResult{
		ArchivePath:    opts.ArchivePath,
		TotalFiles:     totalFiles,
		OriginalSize:   originalSize,
		CompressedSize: compressedSize,
		Ratio:          ratio,
		DurationMs:     time.Since(start).Milliseconds(),
	}, nil
}

// compressZip 执行 ZIP 归档创建
func compressZip(opts CompressOptions) (int, int64, error) {
	absArchive, _ := filepath.Abs(opts.ArchivePath)
	absArchive = filepath.Clean(absArchive)

	for _, src := range opts.SourcePaths {
		absSrc, _ := filepath.Abs(filepath.Clean(src))
		if absSrc == absArchive {
			return 0, 0, fmt.Errorf("输出压缩包路径不能与待压缩源文件相同: %s", opts.ArchivePath)
		}
	}

	outFile, err := os.Create(opts.ArchivePath)
	if err != nil {
		return 0, 0, fmt.Errorf("创建目标文件失败: %w", err)
	}
	closedFile := false
	defer func() {
		if !closedFile {
			_ = outFile.Close()
		}
	}()

	zw := zip.NewWriter(outFile)
	closedZip := false
	defer func() {
		if !closedZip {
			_ = zw.Close()
		}
	}()

	// 注册压缩器等级
	level := getFlateLevel(opts.CompressionLevel)
	if level == flate.NoCompression {
		zw.RegisterCompressor(zip.Deflate, func(out io.Writer) (io.WriteCloser, error) {
			return flate.NewWriter(out, flate.NoCompression)
		})
	} else if level != flate.DefaultCompression {
		zw.RegisterCompressor(zip.Deflate, func(out io.Writer) (io.WriteCloser, error) {
			return flate.NewWriter(out, level)
		})
	}

	var totalFiles int
	var totalBytes int64

	for _, src := range opts.SourcePaths {
		src = filepath.Clean(src)
		if _, err := os.Stat(src); err != nil {
			return totalFiles, totalBytes, fmt.Errorf("读取源文件状态失败 [%s]: %w", src, err)
		}

		baseDir := filepath.Dir(src)
		err = filepath.Walk(src, func(path string, fi os.FileInfo, err error) error {
			if err != nil {
				return err
			}
			absPath, _ := filepath.Abs(path)
			if filepath.Clean(absPath) == absArchive {
				return nil
			}

			relPath, err := filepath.Rel(baseDir, path)
			if err != nil {
				return err
			}
			relPath = filepath.ToSlash(relPath)
			if relPath == "." || relPath == "" {
				return nil
			}

			if fi.IsDir() {
				relPath += "/"
			}

			header, err := zip.FileInfoHeader(fi)
			if err != nil {
				return err
			}
			header.Name = relPath
			if level == flate.NoCompression {
				header.Method = zip.Store
			} else {
				header.Method = zip.Deflate
			}

			w, err := zw.CreateHeader(header)
			if err != nil {
				return fmt.Errorf("创建 ZIP 条目失败 [%s]: %w", relPath, err)
			}

			if !fi.IsDir() {
				f, err := os.Open(path)
				if err != nil {
					return err
				}
				n, copyErr := io.Copy(w, f)
				f.Close()
				if copyErr != nil {
					return copyErr
				}
				totalFiles++
				totalBytes += n
			}

			return nil
		})

		if err != nil {
			return totalFiles, totalBytes, err
		}
	}

	closedZip = true
	if err := zw.Close(); err != nil {
		return totalFiles, totalBytes, fmt.Errorf("写入 ZIP 中央目录失败: %w", err)
	}
	closedFile = true
	if err := outFile.Close(); err != nil {
		return totalFiles, totalBytes, fmt.Errorf("关闭输出压缩包失败: %w", err)
	}

	return totalFiles, totalBytes, nil
}

// compressTarGz 执行 TAR 或 TAR.GZ 归档创建
func compressTarGz(opts CompressOptions, useGzip bool) (int, int64, error) {
	absArchive, _ := filepath.Abs(opts.ArchivePath)
	absArchive = filepath.Clean(absArchive)

	for _, src := range opts.SourcePaths {
		absSrc, _ := filepath.Abs(filepath.Clean(src))
		if absSrc == absArchive {
			return 0, 0, fmt.Errorf("输出压缩包路径不能与待压缩源文件相同: %s", opts.ArchivePath)
		}
	}

	outFile, err := os.Create(opts.ArchivePath)
	if err != nil {
		return 0, 0, fmt.Errorf("创建目标文件失败: %w", err)
	}
	closedFile := false
	defer func() {
		if !closedFile {
			_ = outFile.Close()
		}
	}()

	var writer io.Writer = outFile
	var gw *gzip.Writer
	closedGzip := true

	if useGzip {
		level := getGzipLevel(opts.CompressionLevel)
		gw, err = gzip.NewWriterLevel(outFile, level)
		if err != nil {
			return 0, 0, fmt.Errorf("初始化 GZIP 写入器失败: %w", err)
		}
		closedGzip = false
		defer func() {
			if !closedGzip {
				_ = gw.Close()
			}
		}()
		writer = gw
	}

	tw := tar.NewWriter(writer)
	closedTar := false
	defer func() {
		if !closedTar {
			_ = tw.Close()
		}
	}()

	var totalFiles int
	var totalBytes int64

	for _, src := range opts.SourcePaths {
		src = filepath.Clean(src)
		_, err := os.Stat(src)
		if err != nil {
			return totalFiles, totalBytes, fmt.Errorf("读取源文件状态失败 [%s]: %w", src, err)
		}

		baseDir := filepath.Dir(src)
		err = filepath.Walk(src, func(path string, fi os.FileInfo, err error) error {
			if err != nil {
				return err
			}
			absPath, _ := filepath.Abs(path)
			if filepath.Clean(absPath) == absArchive {
				return nil
			}

			relPath, err := filepath.Rel(baseDir, path)
			if err != nil {
				return err
			}
			relPath = filepath.ToSlash(relPath)
			if relPath == "." || relPath == "" {
				return nil
			}

			header, err := tar.FileInfoHeader(fi, "")
			if err != nil {
				return err
			}
			header.Name = relPath

			if err := tw.WriteHeader(header); err != nil {
				return fmt.Errorf("写入 TAR 头信息失败 [%s]: %w", relPath, err)
			}

			if !fi.IsDir() {
				f, err := os.Open(path)
				if err != nil {
					return err
				}
				n, copyErr := io.Copy(tw, f)
				f.Close()
				if copyErr != nil {
					return copyErr
				}
				totalFiles++
				totalBytes += n
			}

			return nil
		})

		if err != nil {
			return totalFiles, totalBytes, err
		}
	}

	closedTar = true
	if err := tw.Close(); err != nil {
		return totalFiles, totalBytes, fmt.Errorf("写入 TAR 尾帧失败: %w", err)
	}
	if gw != nil {
		closedGzip = true
		if err := gw.Close(); err != nil {
			return totalFiles, totalBytes, fmt.Errorf("写入 GZIP 尾帧失败: %w", err)
		}
	}
	closedFile = true
	if err := outFile.Close(); err != nil {
		return totalFiles, totalBytes, fmt.Errorf("关闭输出压缩包失败: %w", err)
	}

	return totalFiles, totalBytes, nil
}

// getFlateLevel 获取 flate 压缩等级
func getFlateLevel(level string) int {
	switch strings.ToLower(level) {
	case "store":
		return flate.NoCompression
	case "fast":
		return flate.BestSpeed
	case "best":
		return flate.BestCompression
	default:
		return flate.DefaultCompression
	}
}

// getGzipLevel 获取 gzip 压缩等级
func getGzipLevel(level string) int {
	switch strings.ToLower(level) {
	case "store":
		return gzip.NoCompression
	case "fast":
		return gzip.BestSpeed
	case "best":
		return gzip.BestCompression
	default:
		return gzip.DefaultCompression
	}
}
