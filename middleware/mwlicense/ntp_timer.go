package mwlicense

import (
	"strconv"
	"time"

	"github.com/kyle-hy/common/utils"

	"github.com/beevik/ntp"
)

var ntpts = ""      // ntp时间
var tk *time.Ticker // 定时器

func init() {
	tk = time.NewTicker(5 * time.Minute)

	// 国内ntp服务列表
	ntps := map[string]bool{
		"cn.ntp.org.cn":  true,
		"edu.ntp.org.cn": true,
	}
	go func() {
		for range tk.C {
			for ntpAddr := range ntps {
				t, err := ntp.Time(ntpAddr)
				if err == nil {
					updateNtpTs(t.Unix())
					break
				}
			}
		}
	}()
}

// 更新ntp时间
func updateNtpTs(ts int64) {
	str := strconv.FormatInt(ts, 10)
	ntpts = utils.Encrypt([]byte(str), "0l3='e4o9.d")
	return
}

// 获取自定义的时间戳
func timestamp() int64 {
	tn := time.Now().Unix()
	if len(ntpts) == 0 {
		return tn
	}

	// 解密
	le, err := utils.Decrypt(ntpts, "0l3='e4o9.d")
	if err != nil {
		return tn
	}

	// 转时间戳
	ts, err := strconv.ParseInt(string(le), 10, 64)
	if err != nil {
		return tn
	}

	// 系统时间先于ntp则返回系统时间
	if tn >= ts {
		return tn
	}

	return ts
}
