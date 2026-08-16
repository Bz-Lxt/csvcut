# csvcut

按表头名字挑选列，并对后续行按选定顺序裁剪。

```go
c, err := csvcut.New([]string{"a", "b", "c"})
_ = c.Select([]string{"b", "a"})
row, err := c.Apply([]string{"1", "2", "3"})
```

演示命令：

```bash
go run ./cmd/csvcut a,b,c b,a 1,2,3
```
