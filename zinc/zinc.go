package zinc

import (
	"context"
	"fmt"

	client "github.com/zinclabs/sdk-go-zincsearch"
)

// Doc zinc单条数据记录
type Doc map[string]any

// Docs zinc数据记录列表
type Docs []map[string]any

// Config 数据库配置
type Config struct {
	Addr  string `json:"addr"`  // 数据库地址
	Index string `json:"index"` // 数据库名称
	User  string `json:"user"`  // 数据库用户
	Pswd  string `json:"pswd"`  // 数据库密码
}

// Client zincsearch另外封装的client
type Client struct {
	defaultIndex string // 全局默认的索引
	API          *client.APIClient
	auth         client.BasicAuth
}

// NewZincHelper 初始化zinc客户端对象
func NewZincHelper(conf *Config) *Client {
	cfg := client.NewConfiguration()
	if conf.Addr != "" {
		cfg.Servers = client.ServerConfigurations{{URL: conf.Addr}}
	}

	return &Client{
		defaultIndex: conf.Index,
		API:          client.NewAPIClient(cfg),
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
func (c *Client) Match(doc map[string]string, indexes ...string) ([]map[string]interface{}, error) {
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

	// 执行搜索
	resp, r, err := c.API.Search.Search(c.Context(), index).Query(query).Execute()
	if err != nil {
		err = fmt.Errorf("response: %v\terror:%v", r, err)
		return nil, err
	}

	// 提取结果
	var results []map[string]any
	for _, hit := range resp.Hits.Hits {
		results = append(results, hit.GetSource())
	}
	return results, nil
}

// BulkInsert 封装批量插入接口
func (c *Client) BulkInsert(docs Docs, indexes ...string) error {
	index := c.defaultIndex
	if len(indexes) > 0 {
		index = indexes[0]
	}

	query := client.NewMetaJSONIngest()
	query.SetIndex(index)
	query.SetRecords(docs)
	_, r, err := c.API.Document.Bulkv2(c.Context()).Query(*query).Execute()
	if err != nil {
		err = fmt.Errorf("response: %v\terror:%v", r, err)
		return err
	}
	return nil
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
