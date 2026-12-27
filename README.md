# README

## 技术栈

### 后端

- GoLang
- 标准库 `net/http`：实现 HTTP 服务、跨域
- `modernc.org/sqlite`：SQLite 驱动
- 标准库 `database/sql`：数据库操作
- 标准库 `embed`：将 HTML、JS、CSS 资源嵌入程序（前后端分离，没使用服务端渲染（SSR））
- `mmonterroca/docxgo`：DOCX 文档生成
- 标准库 `archive/zip`：由于大部分的 DOCX 库不支持添加分栏线，因此需要手动设置

### 前端

- 原生 HTML、JavaScript、ES Module、fetch() 封装
- `Tailwind CSS`
- `vite`：前端是原生的 HTML、JS。vite 提供开发时候的模块热替换（HMR），以及压缩打包前端项目

## Windows 环境下数据预处理、前后端构建

- 工作目录为：`go.mod` 所在目录
- 使用 `pwsh`、`uv`、`pnpm`、`go`

### 1. 数据库生成

```sql
CREATE TABLE tb_poetry (
    poetry_id INTEGER PRIMARY KEY,
    title     TEXT,
    content   TEXT,
    dynasty   TEXT,
    author    TEXT,
    tags      TEXT
);
```

古诗词数据来源和数据预处理参考：<https://github.com/rainbrookx/datasets/tree/main/byj233--ChinesePoetryLibrary>

### 2. 前端 build

```pwsh
pnpm build
```

### 3. 后端 build

- **注意**：一定要先构建前端，因为使用 GoLang 的 `embed` 嵌入了前端

```pwsh
$env:CGO_ENABLED="0"; go build -o "rain_poetry.exe" .\cmd\server\main.go
```

## 运行截图

### 1. 首页

搜索诗词，勾选所需篇目，多次搜索不会清空已选项，选好后统一下载

![首页](./screenshot/index.png)

### 2. 快速生成

输入诗词起始 ID 与生成数量，快速导出诗词

![快速生成](./screenshot/quick-gen.png)
