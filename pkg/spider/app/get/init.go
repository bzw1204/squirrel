package get

import (
	"strconv"
	"time"

	resty "resty.dev/v3"

	"github.com/bzw1204/squirrel/pkg/spider"
	"github.com/bzw1204/squirrel/pkg/spider/app"
	"github.com/bzw1204/squirrel/pkg/spider/app/utils"
)

type AppGetSpider struct {
	app.BaseAppSpider
	api      *resty.Client
	deviceId string
}

// Init 初始化爬虫
func (this *AppGetSpider) Init(ext spider.SpiderExt) error {
	// 先初始化基础配置，解析出 Url / Ua / Version 等扩展字段
	if err := this.BaseAppSpider.Init(ext); err != nil {
		return err
	}

	// 使用最新的扩展配置创建 resty 客户端
	extJson := this.BaseAppSpider.GetExt()

	this.api = resty.New()

	/*
		ext配置示例：
		{
			"host": "http://122.228.193.2:9988",必需
			"key": "ca94b06ca359d80e",必需
			"get_type": "2", 必需，其他为get1，2为get2
			"path": "/api.php/qijiappapi",可选，没有则根据get_type判断，优先使用config中的path
			"version": "",可选，默认210
			"deviceId": "",可选
			"user_name": "",可选
			"password": "",可选
			"playheaders": ""可选
		}
	*/
	this.api.SetHeaders(map[string]string{
		"User-Agent": func() string {
			if extJson.Ua != "" {
				return extJson.Ua
			}
			return "okhttp/3.14.9"
		}(),
		"Content-Type": "application/x-www-form-urlencoded; charset=UTF-8",
		"app-version-code": func() string {
			if extJson.Version != "" {
				return extJson.Version
			}
			// 默认版本号与原实现保持一致
			return "210"
		}(),
		"app-ui-mode":        "light",
		"app-user-device-id": this.getDeviceId(extJson.DeviceId),
	})
	if extJson.Token != "" {
		this.api.SetHeader("app-user-token", extJson.Token)
	}

	return nil
}

// 获取设备ID
// 优先使用配置中的 deviceId，其次使用本地缓存/生成的 deviceId
func (this *AppGetSpider) getDeviceId(deviceId string) string {
	if deviceId != "" {
		this.deviceId = deviceId
		return deviceId
	}
	if this.deviceId != "" {
		return this.deviceId
	}
	deviceId, err := utils.MD5Hash(strconv.Itoa(int(time.Now().UnixMilli())))
	if err != nil {
		return ""
	}
	this.deviceId = deviceId
	return this.deviceId
}
