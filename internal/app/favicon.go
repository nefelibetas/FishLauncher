package app

import (
	"bytes"
	"encoding/binary"
	"errors"
	"html"
	"image"
	"image/color"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
)

const (
	faviconUserAgent = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) FishLauncher"
	maxIconBytes     = 1 << 20
	maxPageBytes     = 512 << 10
)

var (
	faviconClient     = &http.Client{Timeout: 5 * time.Second}
	linkTagPattern    = regexp.MustCompile(`(?is)<link\b[^>]*>`)
	linkAttrPattern   = regexp.MustCompile(`(?is)([a-z0-9:_-]+)\s*=\s*(?:"([^"]*)"|'([^']*)'|([^\s>]+))`)
	errNotICO         = errors.New("app: not an ICO image")
	pngSignature      = []byte{0x89, 'P', 'N', 'G', 0x0d, 0x0a, 0x1a, 0x0a}
	errUnsupportedICO = errors.New("app: unsupported ICO image")
)

// fetchSiteIcon 根据搜索引擎的地址模板找到站点根，依次尝试常见 favicon
// 路径；都拿不到可解码图片时再读取首页的 <link rel="icon"> 声明的地址。
// 返回解码后的图标和用于缓存落盘的原始字节。支持 PNG/JPEG/GIF/SVG 与
// Windows ICO（包含内嵌 PNG 和 BMP 图标项）。
func fetchSiteIcon(template string) (ui.ImageSource, []byte) {
	parsed, err := url.Parse(strings.ReplaceAll(template, "%s", ""))
	if err != nil || parsed.Host == "" {
		return nil, nil
	}
	scheme := parsed.Scheme
	if scheme != "http" && scheme != "https" {
		scheme = "https"
	}
	origin := scheme + "://" + parsed.Host
	candidates := []string{
		origin + "/favicon.ico",
		origin + "/favicon.png",
		origin + "/apple-touch-icon.png",
		origin + "/apple-touch-icon-precomposed.png",
	}
	seen := make(map[string]struct{}, len(candidates)+4)
	for _, candidate := range candidates {
		seen[candidate] = struct{}{}
		if icon, data := fetchIconURL(candidate); icon != nil {
			return icon, data
		}
	}
	for _, link := range discoverIconLinks(origin + "/") {
		if _, ok := seen[link]; ok {
			continue
		}
		seen[link] = struct{}{}
		if icon, data := fetchIconURL(link); icon != nil {
			return icon, data
		}
	}
	return nil, nil
}

// fetchIconURL 下载一个图标地址并解码；失败或不可解码时返回 nil。成功时
// 同时返回原始字节供图标缓存持久化。
func fetchIconURL(rawURL string) (ui.ImageSource, []byte) {
	request, err := http.NewRequest(http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, nil
	}
	request.Header.Set("User-Agent", faviconUserAgent)
	response, err := faviconClient.Do(request)
	if err != nil {
		return nil, nil
	}
	defer response.Body.Close()
	if response.StatusCode/100 != 2 {
		return nil, nil
	}
	data, err := io.ReadAll(io.LimitReader(response.Body, maxIconBytes))
	if err != nil {
		return nil, nil
	}
	icon, err := decodeIconBytes(data)
	if err != nil {
		return nil, nil
	}
	return icon, data
}

// discoverIconLinks 读取首页 HTML，解析 <link rel="...icon..."> 的 href
// 并解析为绝对地址。只返回前几个候选，页面失败时返回 nil。
func discoverIconLinks(pageURL string) []string {
	request, err := http.NewRequest(http.MethodGet, pageURL, nil)
	if err != nil {
		return nil
	}
	request.Header.Set("User-Agent", faviconUserAgent)
	response, err := faviconClient.Do(request)
	if err != nil {
		return nil
	}
	defer response.Body.Close()
	if response.StatusCode/100 != 2 {
		return nil
	}
	body, err := io.ReadAll(io.LimitReader(response.Body, maxPageBytes))
	if err != nil {
		return nil
	}
	base, err := url.Parse(pageURL)
	if err != nil {
		return nil
	}
	links := make([]string, 0, 4)
	seen := make(map[string]struct{}, 4)
	for _, tag := range linkTagPattern.FindAllString(string(body), -1) {
		attrs := parseTagAttrs(tag)
		if !strings.Contains(strings.ToLower(attrs["rel"]), "icon") {
			continue
		}
		href := strings.TrimSpace(html.UnescapeString(attrs["href"]))
		if href == "" || strings.HasPrefix(strings.ToLower(href), "data:") {
			continue
		}
		ref, err := url.Parse(href)
		if err != nil {
			continue
		}
		resolved := base.ResolveReference(ref).String()
		lower := strings.ToLower(resolved)
		if !strings.HasPrefix(lower, "http://") && !strings.HasPrefix(lower, "https://") {
			continue
		}
		if _, ok := seen[resolved]; ok {
			continue
		}
		seen[resolved] = struct{}{}
		links = append(links, resolved)
		if len(links) >= 6 {
			break
		}
	}
	return links
}

func parseTagAttrs(tag string) map[string]string {
	attrs := make(map[string]string, 4)
	for _, match := range linkAttrPattern.FindAllStringSubmatch(tag, -1) {
		value := match[2]
		if value == "" {
			if match[3] != "" {
				value = match[3]
			} else {
				value = match[4]
			}
		}
		attrs[strings.ToLower(match[1])] = value
	}
	return attrs
}

// decodeIconBytes 先按 MyGo 支持的普通图片格式解码，失败后再按 ICO 解析。
func decodeIconBytes(data []byte) (ui.ImageSource, error) {
	if src, err := ui.DecodeImage(data); err == nil {
		return src, nil
	}
	return decodeICO(data)
}

type icoEntry struct {
	width, height int
	bpp           int
	offset, size  int
}

// decodeICO 解析 Windows ICO 文件，优先选择分辨率最大的图标项。图标项
// 可以是内嵌 PNG，也可以是常见的 32/24/16/8/4/1 位 BMP DIB。
func decodeICO(data []byte) (ui.ImageSource, error) {
	if len(data) < 6 ||
		binary.LittleEndian.Uint16(data[0:2]) != 0 ||
		binary.LittleEndian.Uint16(data[2:4]) != 1 {
		return nil, errNotICO
	}
	count := int(binary.LittleEndian.Uint16(data[4:6]))
	if count <= 0 {
		return nil, errNotICO
	}
	entries := make([]icoEntry, 0, count)
	for i := range count {
		base := 6 + i*16
		if base+16 > len(data) {
			break
		}
		width := int(data[base])
		if width == 0 {
			width = 256
		}
		height := int(data[base+1])
		if height == 0 {
			height = 256
		}
		bpp := int(binary.LittleEndian.Uint16(data[base+6 : base+8]))
		size := int(binary.LittleEndian.Uint32(data[base+8 : base+12]))
		offset := int(binary.LittleEndian.Uint32(data[base+12 : base+16]))
		if size <= 0 || offset < 0 || offset+size > len(data) {
			continue
		}
		entries = append(entries, icoEntry{width: width, height: height, bpp: bpp, offset: offset, size: size})
	}
	if len(entries) == 0 {
		return nil, errNotICO
	}
	sort.SliceStable(entries, func(i, j int) bool {
		areaI := entries[i].width * entries[i].height
		areaJ := entries[j].width * entries[j].height
		if areaI != areaJ {
			return areaI > areaJ
		}
		return entries[i].bpp > entries[j].bpp
	})
	for _, entry := range entries {
		chunk := data[entry.offset : entry.offset+entry.size]
		if len(chunk) >= len(pngSignature) && bytes.Equal(chunk[:len(pngSignature)], pngSignature) {
			if src, err := ui.DecodeImage(chunk); err == nil {
				return src, nil
			}
			continue
		}
		if img, err := decodeICODIB(chunk); err == nil {
			return ui.NewBitmap(img), nil
		}
	}
	return nil, errUnsupportedICO
}

func decodeICODIB(data []byte) (image.Image, error) {
	if len(data) < 40 {
		return nil, errors.New("app: short ICO bitmap")
	}
	headerSize := int(binary.LittleEndian.Uint32(data[0:4]))
	if headerSize < 40 || headerSize > len(data) {
		return nil, errors.New("app: bad ICO bitmap header")
	}
	width := int(int32(binary.LittleEndian.Uint32(data[4:8])))
	rawHeight := int(int32(binary.LittleEndian.Uint32(data[8:12])))
	if width <= 0 || width > 1024 || rawHeight == 0 {
		return nil, errors.New("app: bad ICO bitmap size")
	}
	topDown := rawHeight < 0
	scaledHeight := rawHeight
	if scaledHeight < 0 {
		scaledHeight = -scaledHeight
	}
	height := scaledHeight / 2
	if height <= 0 || height > 1024 {
		return nil, errors.New("app: bad ICO bitmap height")
	}
	bpp := int(binary.LittleEndian.Uint16(data[14:16]))
	compression := binary.LittleEndian.Uint32(data[16:20])
	if compression != 0 {
		return nil, errors.New("app: compressed ICO bitmap")
	}
	if bpp != 1 && bpp != 4 && bpp != 8 && bpp != 16 && bpp != 24 && bpp != 32 {
		return nil, errors.New("app: unsupported ICO bit depth")
	}
	paletteCount := 0
	if bpp <= 8 {
		paletteCount = 1 << bpp
		if used := int(binary.LittleEndian.Uint32(data[32:36])); used > 0 && used < paletteCount {
			paletteCount = used
		}
	}
	offset := headerSize
	if offset+paletteCount*4 > len(data) {
		return nil, errors.New("app: short ICO palette")
	}
	palette := make([]color.NRGBA, paletteCount)
	for i := range paletteCount {
		p := data[offset+i*4:]
		palette[i] = color.NRGBA{R: p[2], G: p[1], B: p[0], A: 255}
	}
	offset += paletteCount * 4
	rowStride := ((width*bpp + 31) / 32) * 4
	pixelBytes := rowStride * height
	if offset+pixelBytes > len(data) {
		return nil, errors.New("app: short ICO pixels")
	}
	maskOffset := offset + pixelBytes
	maskStride := ((width + 31) / 32) * 4
	hasMask := maskOffset+maskStride*height <= len(data)
	hasAlpha := false
	if bpp == 32 {
		for i := offset + 3; i < offset+pixelBytes; i += 4 {
			if data[i] != 0 {
				hasAlpha = true
				break
			}
		}
	}
	img := image.NewNRGBA(image.Rect(0, 0, width, height))
	for y := range height {
		srcY := y
		if !topDown {
			srcY = height - 1 - y
		}
		row := data[offset+srcY*rowStride:]
		var maskRow []byte
		if hasMask {
			maskRow = data[maskOffset+srcY*maskStride:]
		}
		for x := range width {
			var c color.NRGBA
			switch bpp {
			case 32:
				px := row[x*4:]
				alpha := px[3]
				if !hasAlpha {
					alpha = 255
				}
				c = color.NRGBA{R: px[2], G: px[1], B: px[0], A: alpha}
			case 24:
				px := row[x*3:]
				c = color.NRGBA{R: px[2], G: px[1], B: px[0], A: 255}
			case 16:
				value := binary.LittleEndian.Uint16(row[x*2:])
				c = color.NRGBA{
					R: uint8(((value >> 10) & 0x1f) * 255 / 31),
					G: uint8(((value >> 5) & 0x1f) * 255 / 31),
					B: uint8((value & 0x1f) * 255 / 31),
					A: 255,
				}
			default:
				bitPos := x * bpp
				byteIndex := bitPos / 8
				shift := 8 - bpp - bitPos%8
				index := int(row[byteIndex]>>uint(shift)) & ((1 << bpp) - 1)
				if index >= len(palette) {
					index = 0
				}
				c = palette[index]
			}
			if maskRow != nil && maskRow[x/8]&(1<<(7-uint(x%8))) != 0 {
				if bpp != 32 || !hasAlpha {
					c.A = 0
				}
			}
			img.SetNRGBA(x, y, c)
		}
	}
	return img, nil
}
