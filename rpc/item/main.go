package main

import (
	"context"
	item "cost/kitex_gen/cost/item"
	"cost/kitex_gen/cost/item/itemservice"
	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/app/server"
	"log"
	"strconv"
)

var itemImpl *ItemServiceImpl

func main() {
	itemImpl = new(ItemServiceImpl)
	svr := itemservice.NewServer(itemImpl)

	hz := server.New(server.WithHostPorts("0.0.0.0:8889"))

	hz.GET("/api/items", ListItemsHandler)
	hz.POST("/api/items", CreateItemHandler)
	hz.GET("/api/items/:id", GetItemHandler)
	hz.PUT("/api/items/:id", UpdateItemHandler)

	go func() {
		if err := svr.Run(); err != nil {
			log.Printf("RPC server error: %v", err)
		}
	}()

	if err := hz.Run(); err != nil {
		log.Fatal(err)
	}
}

func UpdateItemHandler(ctx context.Context, c *app.RequestContext) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 32)
	if err != nil {
		c.JSON(400, map[string]interface{}{"error": "invalid id format"})
		return
	}
	idInt32 := int32(id)

	var req item.UpdateItemReq
	if err := c.BindJSON(&req); err != nil {
		c.JSON(400, map[string]interface{}{"error": err.Error()})
		return
	}
	req.ItemId = idInt32

	resp, err := itemImpl.UpdateItem(ctx, &req)
	if err != nil {
		c.JSON(500, map[string]interface{}{"error": err.Error()})
		return
	}
	c.JSON(200, resp)
}

func ListItemsHandler(ctx context.Context, c *app.RequestContext) {
	resp, err := itemImpl.ListItems(ctx, &item.ListItemsReq{})
	if err != nil {
		c.JSON(500, map[string]interface{}{"error": err.Error()})
		return
	}
	c.JSON(200, resp)
}

func CreateItemHandler(ctx context.Context, c *app.RequestContext) {
	var req item.CreateItemReq
	if err := c.BindJSON(&req); err != nil {
		c.JSON(400, map[string]interface{}{"error": err.Error()})
		return
	}

	resp, err := itemImpl.CreateItem(ctx, &req)
	if err != nil {
		c.JSON(500, map[string]interface{}{"error": err.Error()})
		return
	}
	c.JSON(200, resp)
}

func GetItemHandler(ctx context.Context, c *app.RequestContext) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 32)
	if err != nil {
		c.JSON(400, map[string]interface{}{"error": "invalid id format"})
		return
	}
	idInt32 := int32(id)
	resp, err := itemImpl.GetItem(ctx, &item.GetItemReq{ItemId: idInt32})
	if err != nil {
		c.JSON(500, map[string]interface{}{"error": err.Error()})
		return
	}
	c.JSON(200, resp)
}
