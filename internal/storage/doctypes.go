package storage

import (
	"path/filepath"
	"strings"
)

// contentTypes maps lowercase extensions (with dot) to MIME types.
var contentTypes = map[string]string{
	// Images / scans
	".pdf":  "application/pdf",
	".png":  "image/png",
	".jpg":  "image/jpeg",
	".jpeg": "image/jpeg",
	".gif":  "image/gif",
	".webp": "image/webp",
	".tif":  "image/tiff",
	".tiff": "image/tiff",

	// Plain / mail
	".txt": "text/plain",
	".md":  "text/markdown",
	".csv": "text/csv",
	".rtf": "application/rtf",
	".eml": "message/rfc822",

	// Microsoft Office — documents
	".doc":  "application/msword",
	".dot":  "application/msword",
	".docx": "application/vnd.openxmlformats-officedocument.wordprocessingml.document",
	".docm": "application/vnd.ms-word.document.macroEnabled.12",
	".dotx": "application/vnd.openxmlformats-officedocument.wordprocessingml.template",

	// Microsoft Office — spreadsheets
	".xls":  "application/vnd.ms-excel",
	".xlt":  "application/vnd.ms-excel",
	".xlsx": "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
	".xlsm": "application/vnd.ms-excel.sheet.macroEnabled.12",
	".xltx": "application/vnd.openxmlformats-officedocument.spreadsheetml.template",

	// Microsoft Office — presentations
	".ppt":  "application/vnd.ms-powerpoint",
	".pot":  "application/vnd.ms-powerpoint",
	".pps":  "application/vnd.ms-powerpoint",
	".pptx": "application/vnd.openxmlformats-officedocument.presentationml.presentation",
	".pptm": "application/vnd.ms-powerpoint.presentation.macroEnabled.12",
	".potx": "application/vnd.openxmlformats-officedocument.presentationml.template",
	".ppsx": "application/vnd.openxmlformats-officedocument.presentationml.slideshow",

	// OpenDocument / LibreOffice / OpenOffice
	".odt":  "application/vnd.oasis.opendocument.text",
	".ott":  "application/vnd.oasis.opendocument.text-template",
	".ods":  "application/vnd.oasis.opendocument.spreadsheet",
	".ots":  "application/vnd.oasis.opendocument.spreadsheet-template",
	".odp":  "application/vnd.oasis.opendocument.presentation",
	".otp":  "application/vnd.oasis.opendocument.presentation-template",
	".odg":  "application/vnd.oasis.opendocument.graphics",
	".otg":  "application/vnd.oasis.opendocument.graphics-template",
	".odm":  "application/vnd.oasis.opendocument.text-master",
	".fodt": "application/vnd.oasis.opendocument.text",
	".fods": "application/vnd.oasis.opendocument.spreadsheet",
	".fodp": "application/vnd.oasis.opendocument.presentation",

	// Apple iWork
	".pages":   "application/vnd.apple.pages",
	".numbers": "application/vnd.apple.numbers",
	".key":     "application/vnd.apple.keynote",
}

// officeBinaryExts need conversion before HUGINN can OCR/analyze them.
var officeBinaryExts = map[string]struct{}{
	".doc": {}, ".dot": {}, ".docx": {}, ".docm": {}, ".dotx": {},
	".xls": {}, ".xlt": {}, ".xlsx": {}, ".xlsm": {}, ".xltx": {},
	".ppt": {}, ".pot": {}, ".pps": {}, ".pptx": {}, ".pptm": {}, ".potx": {}, ".ppsx": {},
	".odt": {}, ".ott": {}, ".ods": {}, ".ots": {}, ".odp": {}, ".otp": {},
	".odg": {}, ".otg": {}, ".odm": {}, ".fodt": {}, ".fods": {}, ".fodp": {},
	".pages": {}, ".numbers": {}, ".key": {},
	".rtf": {},
}

// IsSupportedDocument reports whether the path extension is ingested by VAKT.
func IsSupportedDocument(path string) bool {
	_, ok := contentTypes[strings.ToLower(filepath.Ext(path))]
	return ok
}

// ContentTypeForPath returns a MIME type for a known document extension.
func ContentTypeForPath(path string) string {
	if mime, ok := contentTypes[strings.ToLower(filepath.Ext(path))]; ok {
		return mime
	}
	return "application/octet-stream"
}

// IsOfficeBinary reports office/binary document formats watched by VAKT.
// Most modern OOXML/ODF types are text-extractable by internal/extract;
// legacy OLE binaries may need optional system tools (antiword, soffice, …).
func IsOfficeBinary(path string) bool {
	_, ok := officeBinaryExts[strings.ToLower(filepath.Ext(path))]
	return ok
}
