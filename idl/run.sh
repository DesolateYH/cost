# in root
kitex -module cost .\idl\base.thrift
kitex -module cost .\idl\item.thrift

# in rpc/item
kitex -module cost -service cost.item -use cost/kitex_gen ..\..\idl\item.thrift