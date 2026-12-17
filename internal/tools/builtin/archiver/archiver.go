package archiver

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"

	"toolbox/internal/tools"
)

const ToolID = "archiver"

type Tool struct {
	mu sync.Mutex
}

func New() *Tool {
	return &Tool{}
}

func (t *Tool) Info() tools.Info {
	return tools.Info{
		ID:          ToolID,
		Name:        "压缩与解压",
		Description: "通用归档管理器：支持 ZIP/TAR/GZ/BZ2 快速免解压检视、层级目录树浏览、防 Zip-Slip 越权解压、多格式批量打包与内容即时预览",
		Category:    tools.CatSystem,
		Tags:        []string{"解压", "压缩", "ZIP", "TAR", "GZ", "归档", "文件管理"},
		Keywords: []string{
			"archiver", "zip", "unzip", "tar", "gz", "bz2", "compress", "extract",
			"解压", "压缩", "压缩包", "打包", "归档",
		},
		Icon:     "archive",
		Order:    9,
		Runtime:  tools.RuntimeBackend,
		Stage:    tools.StageStable,
		Version:  "1.0.0",
		DocPath:  "docs/压缩与解压使用说明.md",
		Degraded: "支持免解压快速浏览压缩包结构、CRC32 校验、防越权路径解压与目录递归打包",
	}
}

func (t *Tool) Run(ctx context.Context, payload string) (any, error) {
	var p Payload
	if payload != "" {
		if err := json.Unmarshal([]byte(payload), &p); err != nil {
			return nil, fmt.Errorf("解析请求参数失败: %w", err)
		}
	}

	switch p.Action {
	case ActionInspect:
		if p.ArchivePath == "" {
			return nil, fmt.Errorf("缺少归档文件路径 (archivePath)")
		}
		return InspectArchive(p.ArchivePath)

	case ActionExtract:
		if p.ArchivePath == "" {
			return nil, fmt.Errorf("缺少归档文件路径 (archivePath)")
		}
		if p.TargetDir == "" {
			return nil, fmt.Errorf("缺少解压目标路径 (targetDir)")
		}
		return ExtractArchive(p.ArchivePath, p.TargetDir, p.SelectedFiles, p.Overwrite)

	case ActionExtractTemp:
		internalPath := p.InternalPath
		if internalPath == "" {
			internalPath = p.PreviewPath
		}
		if p.ArchivePath == "" || internalPath == "" {
			return nil, fmt.Errorf("缺少归档文件路径或内部提取文件路径")
		}
		return ExtractSingleFileToTemp(p.ArchivePath, internalPath)

	case ActionCompress:
		if len(p.SourcePaths) == 0 {
			return nil, fmt.Errorf("缺少待压缩的源文件或文件夹列表 (sourcePaths)")
		}
		if p.ArchivePath == "" {
			return nil, fmt.Errorf("缺少目标压缩包路径 (archivePath)")
		}
		return CompressArchive(CompressOptions{
			ArchivePath:      p.ArchivePath,
			SourcePaths:      p.SourcePaths,
			Format:           p.Format,
			CompressionLevel: p.CompressionLevel,
		})

	case ActionReadPreview:
		if p.ArchivePath == "" || p.PreviewPath == "" {
			return nil, fmt.Errorf("缺少归档路径或内部预览文件路径")
		}
		return ReadPreviewWithContext(ctx, p.ArchivePath, p.PreviewPath)

	case ActionSelectArchiveFile:
		return t.selectArchiveFile(ctx, p.DefaultDir)

	case ActionSelectDestDir:
		return t.selectDestDir(ctx, p.DefaultDir)

	case ActionSelectCompressSources:
		return t.selectCompressSources(ctx, p.DefaultDir)

	case ActionSelectCompressDir:
		return t.selectCompressDir(ctx, p.DefaultDir)

	case ActionSelectSaveArchive:
		return t.selectSaveArchive(ctx, p.DefaultDir, p.DefaultName, p.Format)

	case ActionCheckContextMenu:
		return map[string]any{"registered": CheckContextMenuRegistered()}, nil

	case ActionRegisterContextMenu:
		t.mu.Lock()
		err := RegisterContextMenu()
		t.mu.Unlock()
		if err != nil {
			return map[string]any{"success": false, "error": err.Error()}, err
		}
		return map[string]any{"success": true, "message": "已成功添加到 Windows 资源管理器右键菜单！"}, nil

	case ActionUnregisterContextMenu:
		t.mu.Lock()
		err := UnregisterContextMenu()
		t.mu.Unlock()
		if err != nil {
			return map[string]any{"success": false, "error": err.Error()}, err
		}
		return map[string]any{"success": true, "message": "已从 Windows 资源管理器右键菜单中移除。"}, nil

	default:
		return nil, fmt.Errorf("未知的操作指令: %s", p.Action)
	}
}
