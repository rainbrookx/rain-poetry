# README

## 技术栈

### 后端

- GoLang
- 标准库 `net/http`：实现 HTTP 服务、跨域
- `modernc.org/sqlite`：SQLite 驱动
- 标准库 `database/sql`：数据库操作
- 标准库 `embed`：将 HTML、JS、CSS 资源嵌入程序（前后端分离，没使用服务端渲染（SSR））
- `mmonterroca/docxgo`：DOCX 文档生成
- 标准库 `"archive/zip"`：由于大部分的 DOCX 库不支持添加分栏线，因此需要手动设置

### 前端

- 原生 HTML、JavaScript、ES Module、fetch() 封装
- Tailwind CSS
