package models

type TVBox struct {
	Spider    string     `json:"spider,omitempty"`
	Wallpaper string     `json:"wallpaper,omitempty"`
	Logo      string     `json:"logo,omitempty"`
	Sites     []Site     `json:"sites,omitempty"`
	Lives     []Live     `json:"lives,omitempty"`
	Parses    []Parse    `json:"parses,omitempty"`
	Rules     []Rule     `json:"rules,omitempty"`
	DOH       []DOH      `json:"doh,omitempty"`
	Flags     []string   `json:"flags,omitempty"`
	IJK       []IJKGroup `json:"ijk,omitempty"`
	Ads       []string   `json:"ads,omitempty"`
}
type Site struct {
	Key         string     `json:"key"`
	Name        string     `json:"name"`
	Type        int        `json:"type"`
	API         string     `json:"api"`
	Searchable  any        `json:"searchable,omitempty"`  // 可能是 int 或 bool
	QuickSearch any        `json:"quickSearch,omitempty"` // 可能是 int 或 bool
	Filterable  any        `json:"filterable,omitempty"`  // 可能是 int 或 bool
	Changeable  any        `json:"changeable,omitempty"`  // 可能是 int 或 bool 或 string
	PlayerType  int        `json:"playerType,omitempty"`
	Indexs      int        `json:"indexs,omitempty"`
	Ext         any        `json:"ext,omitempty"` // 可能是 string 或 SiteExt 对象
	Style       *SiteStyle `json:"style,omitempty"`
}

// SiteStyle 站点样式配置
type SiteStyle struct {
	Type  string  `json:"type,omitempty"`
	Ratio float64 `json:"ratio,omitempty"`
}

// SiteExt 站点扩展配置（用于对象类型的ext）
type SiteExt struct {
	URL       string `json:"url,omitempty"`
	Host      string `json:"host,omitempty"`
	Site      string `json:"site,omitempty"`
	Ver       int    `json:"ver,omitempty"`
	Version   string `json:"version,omitempty"`
	SiteKey   string `json:"siteKey,omitempty"`
	ListKey   string `json:"listKey,omitempty"`
	ParsesKey string `json:"parsesKey,omitempty"`
	DataKey   string `json:"dataKey,omitempty"`
	DataIv    string `json:"dataIv,omitempty"`
	UA        string `json:"ua,omitempty"`
	JSON      string `json:"json,omitempty"`
	Cookie    string `json:"cookie,omitempty"`
}

// Parse 解析器配置
type Parse struct {
	Name string         `json:"name"`
	Type int            `json:"type"`
	URL  string         `json:"url"`
	Ext  map[string]any `json:"ext,omitempty"`
}

// ParseExt 解析器扩展配置
type ParseExt struct {
	Header map[string]string `json:"header,omitempty"`
}

type Live struct {
	Name       string `json:"name"`
	Type       int    `json:"type"`
	URL        string `json:"url"`
	EPG        string `json:"epg,omitempty"`
	PlayerType int    `json:"playerType,omitempty"` // 播放器类型 1. IJK 2.Exo
	Timeout    int    `json:"timeout,omitempty"`    // 超时时间，单位秒
}

// Rule 规则配置
type Rule struct {
	Name   string   `json:"name"`
	Hosts  []string `json:"hosts,omitempty"`
	Regex  []string `json:"regex,omitempty"`
	Script []string `json:"script,omitempty"`
}

// DOH DNS over HTTPS 配置
type DOH struct {
	Name string   `json:"name"`
	URL  string   `json:"url"`
	IPs  []string `json:"ips,omitempty"`
}

// IJKGroup IJK播放器配置组
type IJKGroup struct {
	Group   string      `json:"group"`
	Options []IJKOption `json:"options,omitempty"`
}

// IJKOption IJK播放器选项
type IJKOption struct {
	Category int    `json:"category"`
	Name     string `json:"name"`
	Value    string `json:"value"`
}
