## 1. 接口概览

| 接口名称         | 请求方式   | 地址示例               |
| ---------------- | ---------- | ---------------------- |
| 模块数据接口(T4) | GET / POST | `/api/vod/:module?`         |
| 模块代理接口     | GET        | `/api/proxy/:module/*` |
| 解析接口         | GET        | `/api/parse?url=`       |

---
## 2. 接口详情

### 2.1 模块数据接口(T4)

- **URL**：`/api/vod/:module`
- **请求方式**：`GET` / `POST`
- **鉴权**：需要 `validatePwd` 验证（通过请求参数如?pwd=dzyyds）
- **Content-Type**：
    - `application/json`
    - `application/x-www-form-urlencoded`

#### 路径参数

| 参数名    | 类型     | 必填 | 说明                    |
|--------|--------|----|-----------------------|
| module | string | 是  | 自定义源文件名称，例如 `app|pan|js|py` |

#### 请求参数（query 或 body）

以下参数根据业务逻辑不同，**只需传递需要的字段**：

| 参数名     | 类型     | 说明                                     |
|---------|--------|----------------------------------------|
| play    | string | 播放链接标识                                 |
| flag    | string | 播放标志（配合 `play` 使用）                     |
| ac      | string | 动作类型，可配合 `t`、`ids`、`action` 等字段        |
| t       | string | 分类 ID（配合 `ac` 使用）                      |
| ids     | string | 详情 ID（逗号分隔）                            |
| action  | string | 执行动作名称                                 |
| value   | string | 执行动作值                                  |
| wd      | string | 搜索关键字                                  |
| quick   | number | 搜索模式（0 普通，1 快速）                        |
| refresh | any    | 强制刷新初始化                                |
| filter  | number | 是否开启筛选（默认 1）                           |
| pg      | number | 页码，默认 1                                |
| ext     | string | Base64 编码的 JSON 筛选参数                   |
| extend  | string | 扩展参数（直接字符串,根据/config路由对应sites的ext属性传递） |
| do      | string | 自定义源适配器，默认ds，可不传                       |

#### 功能分支

接口会根据传参进入不同逻辑：

1. **播放**：`play` 存在 → 调用 `play` 方法
2. **分类**：`ac`、`t` 存在 → 调用 `cate` (ac=list)
3. **详情**：`ac`、`ids` 存在 → 调用 `detail` (ac=detail)
4. **动作**：`ac`、`action` 存在 → 调用 `action` (ac=action)
5. **搜索**：`wd` 存在 → 调用 `search`
6. **刷新**：`refresh` 存在 → 调用 `init`
7. **默认**：返回 `home` + `homeVod` 数据

#### 返回示例

```json
{
  "type": "影视",
  "class": [
    {
      "type_id": "1",
      "type_name": "电影"
    },
    {
      "type_id": "2",
      "type_name": "电视剧"
    }
  ],
  "filters": {},
  "list": [
    {
      "vod_id": "123",
      "vod_name": "示例视频",
      "vod_pic": "http://example.com/img.jpg",
      "vod_remarks": "更新至第1集"
    }
  ]
}
```