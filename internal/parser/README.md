### 解析器需求说明
- 支持json解析
- 支持web嗅探解析
- 支持网盘解析

#### 解析流程

1. 项目启动时初始化解析器
2. 请求来临时，获取url参数拿到待解析的URL
3. 根据平台正则解析需要解析的是什么平台（爱奇艺、优酷、腾讯视频等）
4. 除网盘需要使用cloud解析外，视频平台均使用json解析器和web嗅探解析器，优先使用json解析器
5. 解析器从缓存中获取平台内置或用户提供的解析接口以及黑名单参数采用并发或者轮训的方式进行对视频链接进行解析，直至解析成功或者全部失败。优先使用json解析器，嗅探解析器进行兜底
6. 并发解析时，当有一个解析接口解析成功，则立即取消其他解析接口的解析请求
7. 无论什么解析接口均对外提供统一的返回格式及相应内容

#### 注意事项
1. 由于某些解析接口虽然解析失败，但是会返回正常的状态码，但是提供的内容是该平台的推广视频，所以需要黑名单进行二次判定是否解析成功
2. 正常JSON解析接口返回结果应当是
```json
{
  "code": 200,
  "msg": "解析成功",
  "url": "https://apd-vlive.apdcdn.tc.qq.com/defaultts.tc.qq.com/B_A_YRAqlJgvVaYHglAxaQJVQ3dOSbpZck2zK0KidtMX7FmNWlmc5GFbsoEOBSJxAVsPBPLALloVnk_3ut6G1rxFSK3NLWho4FUfewvoq6DuQbTuY3q7Zy7ey6RPji_FadOg5DAtQ6SK7CJM005M8ieA/svp_50112/2b2jXmZGQsvc2AqoD48UW9ysR6j-VzW2bRdzTYgCYWR_5Dw6cyziEsloGIPkXpea1T6jYrpTBemF5gtgsOTsCpflK3qDIWvMKjuQP8pHWrMAh6OhrHlrSWlO626JCwdWMKoZLQZpzIFT3P9Bpk5yasTQK-521--ehFkzr-BeqR0T3NyCbKleZvzl4OugBBqpfFhr4jhkgf06NFRoXGnG_A/gzc_1000102_0b53wyamqaaazuaf5edudzu4bnwdzc5abtca.f322062.ts.m3u8?ver=4&sdtfrom=v1010&type=m3u8&platform=10201&ver=0&sp=1&guid=903aa183dc8dafe76de65147bc7e14c7",
  "data": {
    "title": "太平年_01",
    "type": "m3u8",
    "quality": {
      "code": "hd",
      "name": "标清"
    },
    "from": "https://v.qq.com/x/cover/mzc00200t8ofhws.html"
  },
  "time": 0.901701
}
```
其中 code,msg,url是必定字段
