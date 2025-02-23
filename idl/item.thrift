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

struct GetItemResp {
  1: Item item
  255: base.BaseResp baseResp
}

service ItemService {
  GetItemResp getItem(1: GetItemReq req)
}