package zinc

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	client "github.com/zinclabs/sdk-go-zincsearch"
)

// Doc zinc单条数据记录
type Doc map[string]any

// Docs zinc数据记录列表
type Docs []map[string]any

const (
	// Standard 英文分词器,中文会拆成单字
	Standard = "standard"
	// GseSearch 中文搜索模式
	GseSearch = "gse_search"
	// GseStandard 中文精准分割
	GseStandard = "gse_standard"
)

// Config 数据库配置
type Config struct {
	Addr     string `json:"addr"`     // 数据库地址
	Index    string `json:"index"`    // 数据库名称
	User     string `json:"user"`     // 数据库用户
	Pswd     string `json:"pswd"`     // 数据库密码
	Analyzer string `json:"analyzer"` // 分词器
}

// Client zincsearch另外封装的client
type Client struct {
	defaultIndex    string // 全局默认的索引
	defaultAnalyzer string // 全局默认的分词器

	API  *client.APIClient
	auth client.BasicAuth
}

// NewZincHelper 初始化zinc客户端对象
func NewZincHelper(conf *Config) *Client {
	cfg := client.NewConfiguration()
	if conf.Addr != "" {
		cfg.Servers = client.ServerConfigurations{{URL: conf.Addr}}
	}

	return &Client{
		defaultIndex:    conf.Index,
		defaultAnalyzer: conf.Analyzer,
		API:             client.NewAPIClient(cfg),
		auth: client.BasicAuth{
			UserName: conf.User,
			Password: conf.Pswd,
		},
	}
}

// Context 查询配置上下文
func (c *Client) Context() context.Context {
	return context.WithValue(context.Background(), client.ContextBasicAuth, c.auth)
}

// Match 模糊匹配查询
func (c *Client) Match(maxSize int32, doc map[string]string, indexes ...string) ([]map[string]any, error) {
	index := c.defaultIndex
	if len(indexes) > 0 {
		index = indexes[0]
	}

	// 构造多个 Match 条件
	subQueries := []client.MetaQuery{}
	for key, value := range doc {
		matchQuery := *client.NewMetaMatchQuery()
		matchQuery.SetQuery(value)
		matches := map[string]client.MetaMatchQuery{key: matchQuery}
		subQuery := *client.NewMetaQuery()
		subQuery.SetMatch(matches)
		subQueries = append(subQueries, subQuery)
	}

	// 构造 Bool Should 查询
	boolQuery := *client.NewMetaBoolQuery()
	boolQuery.SetShould(subQueries)
	queryQuery := *client.NewMetaQuery()
	queryQuery.SetBool(boolQuery)

	// 设置最终查询
	query := *client.NewMetaZincQuery() // V1ZincQuery | Query
	query.SetQuery(queryQuery)
	query.SetSize(maxSize)

	// 执行搜索
	resp, r, err := c.API.Search.Search(c.Context(), index).Query(query).Execute()
	if err != nil {
		err = fmt.Errorf("response: %v\terror:%v", r, err)
		return nil, err
	}

	// 按分值排序
	hits := resp.GetHits().Hits
	// sort.Slice(hits, func(i, j int) bool {
	// 	return hits[i].GetScore() > hits[j].GetScore()
	// })

	// 提取结果
	var results []map[string]any
	for _, hit := range hits {
		source := hit.GetSource()
		source["_score"] = hit.GetScore()
		results = append(results, hit.GetSource())
	}
	return results, nil
}

// Insert 封装批量插入接口
func (c *Client) Insert(doc Doc, indexes ...string) (string, error) {
	index := c.defaultIndex
	if len(indexes) > 0 {
		index = indexes[0]
	}

	resp, _, err := c.API.Document.Index(c.Context(), index).Document(doc).Execute()
	if err != nil {
		return "", err
	}
	return resp.GetId(), nil
}

// BulkInsert 封装批量插入接口
func (c *Client) BulkInsert(docs Docs, indexes ...string) (int, error) {
	index := c.defaultIndex
	if len(indexes) > 0 {
		index = indexes[0]
	}

	query := client.NewMetaJSONIngest()
	query.SetIndex(index)
	query.SetRecords(docs)
	resp, r, err := c.API.Document.Bulkv2(c.Context()).Query(*query).Execute()
	if err != nil {
		err = fmt.Errorf("response: %v\terror:%v", r, err)
		return 0, err
	}
	return int(resp.GetRecordCount()), nil
}

// Update 根据ID更新数据
func (c *Client) Update(id string, doc Doc, indexes ...string) (string, error) {
	index := c.defaultIndex
	if len(indexes) > 0 {
		index = indexes[0]
	}

	resp, r, err := c.API.Document.Update(c.Context(), index, id).Document(doc).Execute()
	if err != nil {
		err = fmt.Errorf("response: %v\terror:%v", r, err)
		return "", err
	}

	return resp.GetId(), nil
}

// Analysis 内容分词
func (c *Client) Analysis(text string, analyzer ...string) ([]string, error) {
	anlz := GseSearch
	if len(analyzer) > 0 {
		anlz = analyzer[0]
	}
	doc := map[string]any{
		"analyzer": anlz,
		"text":     text,
	}

	resp, _, err := c.API.Index.Analyze(c.Context()).Query(doc).Execute()
	if err != nil {
		err = fmt.Errorf("response: %v\terror:%v", resp, err)
		return nil, err
	}

	tokens := []string{}
	for _, r := range resp.Tokens {
		tokens = append(tokens, *r.Token)
	}
	return tokens, nil
}

// Create 创建索引库,默认为中文搜索分词器
func (c *Client) Create(shardNum int32, indexName ...string) error {
	idx := c.defaultIndex
	if len(indexName) > 0 {
		idx = indexName[0]
	}

	index := *client.NewMetaIndexSimple()
	index.SetName(idx)
	index.SetShardNum(shardNum)

	// 索引分词器
	analysis := client.NewMetaIndexAnalysis()
	alz := map[string]client.MetaAnalyzer{
		"default": {Type: &c.defaultAnalyzer},
	}
	analysis.SetAnalyzer(alz)
	setting := client.NewMetaIndexSettings()
	setting.SetAnalysis(*analysis)
	index.SetSettings(*setting)
	_, _, err := c.API.Index.Create(c.Context()).Data(index).Execute()
	if err != nil {
		return err
	}

	return nil
}

// Exists 索引库是否存在
func (c *Client) Exists(indexName ...string) error {
	idx := c.defaultIndex
	if len(indexName) > 0 {
		idx = indexName[0]
	}

	_, _, err := c.API.Index.Exists(c.Context(), idx).Execute()
	if err != nil {
		return err
	}

	return nil
}

// GetMapping 获取索引字段属性映射
func (c *Client) GetMapping(indexName ...string) (map[string]any, error) {
	idx := c.defaultIndex
	if len(indexName) > 0 {
		idx = indexName[0]
	}

	mp, _, err := c.API.Index.GetMapping(c.Context(), idx).Execute()
	if err != nil {
		return nil, err
	}

	return mp, nil
}

// SetMapping 设置索引字段属性映射
func (c *Client) SetMapping(mapping *client.MetaMappings, indexName ...string) error {
	idx := c.defaultIndex
	if len(indexName) > 0 {
		idx = indexName[0]
	}

	_, _, err := c.API.Index.SetMapping(c.Context(), idx).Mapping(*mapping).Execute()
	if err != nil {
		return err
	}

	return nil
}

// LoadMapping 加载zincsearch的Mapping配置
func LoadMapping(filename string) (*client.MetaMappings, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}

	var mapping client.MetaMappings
	err = json.Unmarshal(data, &mapping)
	if err != nil {
		return nil, err
	}
	return &mapping, nil
}
