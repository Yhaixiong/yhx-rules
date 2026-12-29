# yhx-rules

自定义 mihomo 规则集，编译为 `.mrs` 格式。

## 分类

### 域名规则 (geosite)

| 名称 | 说明 | 用途 |
|------|------|------|
| `us` | 必须走美国 IP 的域名（AI 服务 + 流媒体） | 确保 ChatGPT/Claude/Gemini 等不走 HK 节点 |
| `ads` | 广告域名 | 全部拦截 |
| `cn` | 国内域名 | 直连 |

### IP 规则 (geoip)

| 名称 | 说明 | 用途 |
|------|------|------|
| `us` | 美国 IP 段 | 配合 geosite/us 做兜底 |
| `cn` | 国内 IP 段 | 直连 |

## 使用方法

在 mihomo 配置中添加 rule-providers：

```yaml
rule-providers:
  yhx-us-domain:
    type: http
    behavior: domain
    format: mrs
    url: https://cdn.jsdelivr.net/gh/Yhaixiong/yhx-rules@meta-rule/geo/geosite/us.mrs
    interval: 86400

  yhx-ads-domain:
    type: http
    behavior: domain
    format: mrs
    url: https://cdn.jsdelivr.net/gh/Yhaixiong/yhx-rules@meta-rule/geo/geosite/ads.mrs
    interval: 86400

  yhx-cn-domain:
    type: http
    behavior: domain
    format: mrs
    url: https://cdn.jsdelivr.net/gh/Yhaixiong/yhx-rules@meta-rule/geo/geosite/cn.mrs
    interval: 86400

  yhx-us-ip:
    type: http
    behavior: ipcidr
    format: mrs
    url: https://cdn.jsdelivr.net/gh/Yhaixiong/yhx-rules@meta-rule/geo/geoip/us.mrs
    interval: 86400

  yhx-cn-ip:
    type: http
    behavior: ipcidr
    format: mrs
    url: https://cdn.jsdelivr.net/gh/Yhaixiong/yhx-rules@meta-rule/geo/geoip/cn.mrs
    interval: 86400
```

然后在 rules 中引用：

```yaml
rules:
  # 国内域名直连
  - RULE-SET,yhx-cn-domain,DIRECT

  # 广告拦截
  - RULE-SET,yhx-ads-domain,REJECT

  # 美国 AI/流媒体 → 走美国节点
  - RULE-SET,yhx-us-domain,🇺🇸 US

  # IP 兜底
  - RULE-SET,yhx-cn-ip,DIRECT
  - RULE-SET,yhx-us-ip,🇺🇸 US
```

## 数据来源

域名和 IP 数据来自 [MetaCubeX/meta-rules-dat](https://github.com/MetaCubeX/meta-rules-dat)，
通过 `include:` 指令组合自定义分类，编译为 `.mrs` 格式。

## 自动更新

- 每周一 UTC 04:00 自动拉取最新上游数据并重新编译
- 修改 `src/` 下的源文件也会触发构建
- 产物发布在 `meta-rule` 分支

## 本地构建

```bash
go build -o compiler ./cmd/compiler/
./compiler
# 输出在 out/geo/geosite/*.mrs 和 out/geo/geoip/*.mrs
```