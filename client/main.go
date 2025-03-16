// Copyright 2021 CloudWeGo Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
//

package main

import (
	"context"
	"cost/kitex_gen/cost/item"
	"cost/kitex_gen/cost/item/itemservice"
	"fmt"
	"github.com/cloudwego/kitex/client"
	"github.com/samber/lo"
	"log"
)

func main() {
	client, err := itemservice.NewClient("hello", client.WithHostPorts("0.0.0.0:8888"))
	if err != nil {
		log.Fatal(err)
	}
	for {
		// Create a new item
		_, err := client.CreateItem(context.Background(), &item.CreateItemReq{
			Name:                     "Test Item",
			Category:                 lo.ToPtr("Test Category"),
			BuyDate:                  lo.ToPtr("2024-03-20"),
			BuyPrice:                 lo.ToPtr(99.99),
			UsageFrequencyPeriodDay:  lo.ToPtr(int32(7)),
			UsageFrequencyPeriodTime: lo.ToPtr(int32(3)),
		})
		if err != nil {
			log.Fatal(err)
		}

		items, err := client.ListItems(context.Background(), &item.ListItemsReq{})
		if err != nil {
			return
		}
		fmt.Println(items)

		//resp, err := client.GetItem(context.Background(), &item.GetItemReq{
		//	ItemId: createResp.Item.ItemId,
		//})
		//if err != nil {
		//	log.Fatal(err)
		//}
		//log.Println(resp)
	}
}
