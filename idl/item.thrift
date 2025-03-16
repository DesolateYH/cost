namespace go cost.item

include "base.thrift"

struct Item {
  1: i32 item_id,
  2: optional string name,
  3: optional string category,
  4: optional string buy_date,
  5: optional double buy_price,
  6: optional i32 usage_frequency_period_day,
  7: optional i32 usage_frequency_period_time,
  8: optional i32 column_name,
  9: optional string updated_at,
 10: optional string created_at
}

struct GetItemReq {
  1: required i32 item_id
}

struct ItemResp {
  1: Item item
  255: base.BaseResp base_resp
}

struct CreateItemReq {
  1: required string name,
  2: optional string category,
  3: optional string buy_date,
  4: optional double buy_price,
  5: optional i32 usage_frequency_period_day,
  6: optional i32 usage_frequency_period_time,
  7: optional i32 column_name
}

struct UpdateItemReq {
  1: required i32 item_id,
  2: optional string name,
  3: optional string category,
  4: optional string buy_date,
  5: optional double buy_price,
  6: optional i32 usage_frequency_period_day,
  7: optional i32 usage_frequency_period_time,
  8: optional i32 column_name
}

struct ListItemsReq {
  1: optional i32 offset
  2: optional i32 limit
}

struct ListItemsResp {
  1: list<Item> items
  2: i32 total
  255: base.BaseResp base_resp
}

service ItemService {
  ItemResp getItem(1: GetItemReq req)
  ItemResp createItem(1: CreateItemReq req)
  ItemResp updateItem(1: UpdateItemReq req)
  ListItemsResp ListItems(1: ListItemsReq req)
}