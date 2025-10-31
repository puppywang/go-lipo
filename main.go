package main

import (
	"encoding/binary"
	"fmt"
	"io"
	"log"
	"os"

	// 导入 debug/macho 包
	"debug/macho"
)

// ArchInfo 结构用于存储每个架构文件的信息
type ArchInfo struct {
	Name    string // 文件名
	CPU     macho.Cpu
	SubCPU  uint32
	File    *os.File
	Stat    os.FileInfo
	Header  macho.FatArchHeader
	Padding uint64 // 在该文件数据之前需要多少填充字节
}

// 16KB 字节对齐
const defaultAlignPower = 14 // 2^14 = 16384
const defaultAlignment = uint64(1 << defaultAlignPower)

// FatHeader 定义 Fat Binary 的头部结构
type FatHeader struct {
	Magic uint32
	Narch uint32
}

// -----------------------------------------------------------------
// 新增: readMachoHeader 函数
// 从 Mach-O 文件中读取正确的 CPU 和 SubCPU 类型
// -----------------------------------------------------------------
func readMachoHeader(filename string) (macho.Cpu, uint32, error) {
	f, err := macho.Open(filename)
	if err != nil {
		return 0, 0, fmt.Errorf("无法打开 Mach-O 文件: %v", err)
	}
	defer f.Close()

	return f.Cpu, f.SubCpu, nil
}

func main() {
	// --- 1. (新) 解析命令行参数 ---
	// 我们将手动解析 os.Args 来匹配您要的语法
	var outputFile string
	var inputFiles []string

	args := os.Args[1:] // 获取所有参数，跳过程序名称
	if len(args) == 0 {
		log.Fatal("用法: go-lipo <input_file_1> <input_file_2> ... -o <output_file>\n" +
			"示例: go-lipo app.x64 app.arm64 -o app.universal")
	}

	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch arg {
		case "-o":
			if i+1 >= len(args) {
				log.Fatal("错误: -o 标志需要一个文件名")
			}
			outputFile = args[i+1]
			i++ // 跳过下一个参数 (文件名)
		case "-bin":
			// 这是一个您示例中的标志，我们简单地忽略它
			// 这样 `go-lipo -bin file1 file2 -o out` 也能工作
		default:
			// 假设这是一个输入文件
			inputFiles = append(inputFiles, arg)
		}
	}

	// 检查参数是否有效
	if outputFile == "" {
		log.Fatal("错误: 必须使用 -o <filename> 指定输出文件")
	}
	if len(inputFiles) < 2 {
		log.Fatal("错误: 至少需要两个输入文件")
	}

	log.Printf("开始创建 Fat Binary: %s", outputFile)
	log.Printf("输入文件: %v", inputFiles)

	// --- 2. (新) 动态构建 ArchInfo 列表 ---
	archs := make([]*ArchInfo, 0, len(inputFiles))

	// 这个循环现在用于打开文件并填充 archs 列表
	for _, filename := range inputFiles {
		// 从 Mach-O 文件中读取正确的架构信息
		cpu, subcpu, err := readMachoHeader(filename)
		if err != nil {
			log.Fatalf("错误: 无法读取文件 %s 的架构信息: %v", filename, err)
		}

		f, err := os.Open(filename)
		if err != nil {
			log.Fatalf("错误: 无法打开输入文件 %s: %v", filename, err)
		}
		// 注意: defer f.Close() 将在下一步中执行

		stat, err := f.Stat()
		if err != nil {
			log.Fatalf("错误: 无法获取文件 %s 的信息: %v", filename, err)
		}

		// 将新信息添加到列表中
		archs = append(archs, &ArchInfo{
			Name:   filename,
			CPU:    cpu,
			SubCPU: subcpu,
			File:   f,
			Stat:   stat,
		})
		log.Printf("- 找到架构文件: %s (大小: %d 字节, 架构: %s)", filename, stat.Size(), cpu.String())
	}

	// (新) 单独的循环来延迟关闭所有已成功打开的文件
	for _, arch := range archs {
		defer arch.File.Close()
	}

	// --- 3. 创建输出文件 ---
	out, err := os.Create(outputFile)
	if err != nil {
		log.Fatalf("错误: 无法创建输出文件 %s: %v", outputFile, err)
	}
	defer out.Close()

	// --- 4. 计算布局 (Offsets, Padding) ---
	// (此部分代码与之前完全相同)
	headerSize := uint64(binary.Size(FatHeader{}) + len(archs)*binary.Size(macho.FatArchHeader{}))
	currentOffset := headerSize

	for _, arch := range archs {
		padding := (defaultAlignment - (currentOffset % defaultAlignment)) % defaultAlignment
		arch.Padding = padding
		currentOffset += padding

		arch.Header = macho.FatArchHeader{
			Cpu:    arch.CPU,
			SubCpu: arch.SubCPU,
			Offset: uint32(currentOffset),
			Size:   uint32(arch.Stat.Size()),
			Align:  defaultAlignPower,
		}
		currentOffset += uint64(arch.Stat.Size())
	}

	// --- 5. 写入 Fat Header ---
	// (此部分代码与之前完全相同)
	log.Println("正在写入 Fat Header...")
	fatHeader := FatHeader{
		Magic: macho.MagicFat,
		Narch: uint32(len(archs)),
	}
	if err := binary.Write(out, binary.BigEndian, fatHeader); err != nil {
		log.Fatalf("错误: 写入 Fat Header 失败: %v", err)
	}

	// --- 6. 写入所有的 Arch Headers ---
	// (此部分代码与之前完全相同)
	for _, arch := range archs {
		log.Printf("- 写入架构头部: %s", arch.Name)
		if err := binary.Write(out, binary.BigEndian, arch.Header); err != nil {
			log.Fatalf("错误: 写入 Arch Header (%s) 失败: %v", arch.Name, err)
		}
	}

	// --- 7. 写入数据 (Padding + File Content) ---
	// (此部分代码与之前完全相同)
	for _, arch := range archs {
		// 7a. 写入填充
		if arch.Padding > 0 {
			log.Printf("为 %s 写入 %d 字节的填充", arch.Name, arch.Padding)
			paddingBytes := make([]byte, arch.Padding)
			if _, err := out.Write(paddingBytes); err != nil {
				log.Fatalf("错误: 写入填充 (%s) 失败: %v", arch.Name, err)
			}
		}

		// 7b. 写入文件内容
		log.Printf("正在写入 %s 的 %d 字节数据...", arch.Name, arch.Stat.Size())
		if _, err := arch.File.Seek(0, io.SeekStart); err != nil {
			log.Fatalf("错误: 无法重置文件指针 (%s): %v", arch.Name, err)
		}
		written, err := io.Copy(out, arch.File)
		if err != nil {
			log.Fatalf("错误: 写入文件数据 (%s) 失败: %v", arch.Name, err)
		}
		if written != int64(arch.Header.Size) {
			log.Fatalf("错误: 写入大小不匹配 (%s). 预期 %d, 实际 %d", arch.Name, arch.Header.Size, written)
		}
	}

	log.Printf("✅ 成功创建: %s", outputFile)
}
