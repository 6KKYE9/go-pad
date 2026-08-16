# go-pad

对齐文本用的小填充工具。左对齐、右对齐、居中，指定宽度和填充字符，超长就原样返回不截断。

中文按一个字符算，所以和英文混排时宽度是按"看到的字数"来量的，不会把中文拆成两半。

## 装

```bash
go build -o pad ./cmd/pad
```

## 用

```bash
echo "hi" | ./pad -width 6 -side right      # "hi    "
echo "hi" | ./pad -width 6 -side left       # "    hi"
echo "hi" | ./pad -width 6 -side center     # "  hi  "
echo "hi" | ./pad -width 6 -pad = -side left # "====hi"
```

参数：
- `-side`：`left` / `right` / `center`，默认 `right`
- `-width`：目标宽度，默认 10
- `-pad`：填充字符，默认空格

## 当库用

```go
import "pad"

pad.PadRight("ab", '*', 5)   // "ab***"
pad.PadLeft("ab", '*', 5)    // "***ab"
pad.PadCenter("ab", '*', 6)  // "**ab**"
```

## License

MIT
