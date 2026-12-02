package textconv

import "strings"

// ASSColumns describes the timing and text columns in a Dialogue event.
type ASSColumns struct{ Start, End, Text int }

// EditASSDialogue applies an edit to Dialogue fields while preserving every other line.
// The text column is last in ASS/SSA and may contain arbitrary commas.
func EditASSDialogue(input string, edit func(fields []string, columns ASSColumns)) string {
	var out strings.Builder
	out.Grow(len(input))
	inEvents := false
	count := 10
	columns := ASSColumns{Start: 1, End: 2, Text: 9}
	for len(input) > 0 {
		end := strings.IndexAny(input, "\r\n")
		if end < 0 {
			end = len(input)
		}
		line := input[:end]
		next := end
		if strings.HasPrefix(input[end:], "\r\n") {
			next += 2
		} else if end < len(input) {
			next++
		}
		trimmed := strings.TrimSpace(strings.TrimPrefix(line, "\ufeff"))
		if strings.HasPrefix(trimmed, "[") {
			inEvents = strings.EqualFold(trimmed, "[Events]")
			count, columns = 10, ASSColumns{Start: 1, End: 2, Text: 9}
		}
		if inEvents {
			kind, value, ok := strings.Cut(line, ":")
			if ok {
				switch strings.ToLower(strings.TrimSpace(kind)) {
				case "format":
					names := strings.Split(value, ",")
					count = len(names)
					columns = ASSColumns{Start: -1, End: -1, Text: -1}
					for i, name := range names {
						switch strings.ToLower(strings.TrimSpace(name)) {
						case "start":
							columns.Start = i
						case "end":
							columns.End = i
						case "text":
							columns.Text = i
						}
					}
				case "dialogue":
					if columns.Text >= 0 && columns.Text == count-1 {
						fields := strings.SplitN(value, ",", count)
						if len(fields) == count {
							edit(fields, columns)
							line = kind + ":" + strings.Join(fields, ",")
						}
					}
				}
			}
		}
		out.WriteString(line)
		out.WriteString(input[end:next])
		input = input[next:]
	}
	return out.String()
}

// ConvertASS converts dialogue characters only, keeping style data, tags and escapes intact.
func ConvertASS(input, mode string) string {
	if mode == "" || mode == "off" {
		return input
	}
	return EditASSDialogue(input, func(fields []string, columns ASSColumns) {
		fields[columns.Text] = convertASSText(fields[columns.Text], mode)
	})
}

func convertASSText(input, mode string) string {
	var out strings.Builder
	for rest := input; len(rest) > 0; {
		i := strings.IndexByte(rest, '{')
		if i < 0 {
			out.WriteString(Convert(rest, mode))
			break
		}
		end := strings.IndexByte(rest[i+1:], '}')
		if end < 0 {
			out.WriteString(Convert(rest, mode))
			break
		}
		out.WriteString(Convert(rest[:i], mode))
		end += i + 2
		out.WriteString(rest[i:end])
		rest = rest[end:]
	}
	return out.String()
}
