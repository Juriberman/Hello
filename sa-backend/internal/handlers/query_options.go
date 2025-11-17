package handlers

import (
	"strconv"

	"github.com/gin-gonic/gin"
	dynamicquery "github.com/mairuu/sa-backend/pkg/dynamic_query"
)

const (
	DefaultPage  = 1
	DefaultLimit = 10
	MaxLimit     = 100
	MinPage      = 1
	MinLimit     = 1
)

type QueryOptionBuilder struct {
	parser *dynamicquery.Parser
}

func NewQueryOptionBuilder(parser *dynamicquery.Parser) *QueryOptionBuilder {
	return &QueryOptionBuilder{
		parser: parser,
	}
}

func (h *QueryOptionBuilder) Build(ctx *gin.Context) (*dynamicquery.QueryOption, error) {
	return buildQueryOption(h.parser, ctx)
}

func buildQueryOption(parser *dynamicquery.Parser, ctx *gin.Context) (*dynamicquery.QueryOption, error) {
	page, limit := parsePagination(ctx)

	order, err := parseOrderExpression(parser, ctx.Query("order"))
	if err != nil {
		return nil, err
	}

	filter, err := parseFilterExpression(parser, ctx.Query("filter"))
	if err != nil {
		return nil, err
	}

	option := &dynamicquery.QueryOption{
		Filter: filter,
		Order:  order,
		Pagination: &dynamicquery.PaginationSpec{
			Page:     page,
			PageSize: limit,
		},
	}

	return option, nil
}

func parsePagination(ctx *gin.Context) (int, int) {
	page, _ := strconv.Atoi(ctx.DefaultQuery("page", strconv.Itoa(DefaultPage)))
	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", strconv.Itoa(DefaultLimit)))

	if page < MinPage {
		page = DefaultPage
	}

	if limit < MinLimit || limit > MaxLimit {
		limit = DefaultLimit
	}

	return page, limit
}

func parseOrderExpression(parser *dynamicquery.Parser, orderQuery string) (*dynamicquery.OrderExpression, error) {
	if orderQuery == "" {
		return nil, nil
	}

	return parser.ParseOrder(orderQuery)
}

func parseFilterExpression(parser *dynamicquery.Parser, filterQuery string) (*dynamicquery.FilterExpression, error) {
	if filterQuery == "" {
		return nil, nil
	}

	return parser.ParseFilter(filterQuery)
}
