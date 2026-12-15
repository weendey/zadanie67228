package modifiers

import(
  "financialExchange/enum"
)

func Mutate(Quantity float64) func(orderSell, orderBuy enum.Order) error{
  return func(orderSell, orderBuy enum.Order) error{
    orderSell.Filled += Quantity
    orderBuy.Filled += Quantity

    if orderSell.Filled >= orderSell.Quantity{
      orderSell.Status = enum.OrderStatusFilled
    } else{
      orderSell.Status = enum.OrderStatusPartiallyFilled
    }

    if orderBuy.Filled >= orderBuy.Quantity{
      orderBuy.Status = enum.OrderStatusFilled
    } else{
      orderBuy.Status = enum.OrderStatusPartiallyFilled
    }

    return nil
  }
}