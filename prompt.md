# 项目：读书笔记API

从0做一个Go读书笔记API，用Gin开发，数据存SQLite。需要维护图书和摘录两层数据：图书包含书名、作者和阅读状态，摘录关联图书并包含原文、页码、个人想法和是否重点标记。支持按图书筛选摘录、查看重点摘录、新增修改删除。代码按企业分层结构组织：cmd/server/main.go、internal/config、internal/model、internal/repository、internal/service、internal/handler、internal/router、internal/middleware、migrations。查询接口支持分页并返回总数和页码信息，时间字段统一使用ISO8601格式。
