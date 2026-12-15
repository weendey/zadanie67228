package main

import (
  "financialExchange/storage"
  "financialExchange/enum"
  "financialExchange/modifiers"
  "financialExchange/matching"
  "fmt"
  "log/slog"
  "os"
  "uuid"
  "time"
)

func main(){
  options := slog.HandlerOptions{
    Level: slog.LevelInfo,
  }
  handler := slog.NewJSONHandler(os.Stdout, &options)
  logger := slog.New(handler)

  

  orderBook := storage.NewStore[uuid.UUID, enum.Order](10)

  uuidOrder1 := uuid.NewV7()
  uuidOrder2 := uuid.NewV7()

  now := time.Now().UTC()

  orderBuy :=   enum.Order{
            ID: uuidOrder1,
            TraderID: uuid.NewV4(),
            Side: enum.SideBuy,
            Type: enum.OrderTypeLimit,
            Symbo: "USD",
            Price: 1000.00,
            Quantity: 2.00,
            Filled: 0.00,
            Status: enum.OrderStatusNew,
            CreatedAt: now,
            UpdatedAt: now,
              }

  

  orderSell :=   enum.Order{
            ID: uuidOrder2,
            TraderID: uuid.NewV4(),
            Side: enum.SideSell,
            Type: enum.OrderTypeLimit,
            Symbo: "USD",
            Price: 1000.00,
            Quantity: 1.00,
            Filled: 0.00,
            Status: enum.OrderStatusNew,
            CreatedAt: now,
            UpdatedAt: now,
            }

  fmt.Scanln()

  logger.Info("Заявки созданы", "buy_order", orderBuy, "sell_order", orderSell)
  orderBook.Put(uuidOrder1, orderBuy)
  orderBook.Put(uuidOrder2, orderSell)

  fmt.Scanln()

  matchOrders(orderBook, orderBuy.ID, orderSell.ID, logger)



  // orderBook.Update(uuidOrder1,  modifiers.ModifierForOrder(orderSell.Quantity))
  // orderBook.Update(uuidOrder2,  modifiers.ModifierForOrder(orderBuy.Quantity))
  
  fmt.Scanln()
}

func matchOrders(storage *storage.Store[uuid.UUID, enum.Order], buyID, sellID uuid.UUID, logger *slog.Logger) {
  buyOrder, buyOK := storage.Get(buyID)
  sellOrder, sellOK := storage.Get(sellID)

  if !buyOK, !sellOK {
    logger.Error("Возникли ошибки с поиском заказов в хранилище")
    return
  }
  errCanMatch := matching.CanMatch(&sellOrder, &buyOrder)
  if errCanMatch != nil {
    logger.Error("Matching невозможен", "Error", errCanMatch)
    return
  }
  if buyOrder.Symbo != sellOrder.Symbo {
    logger.Warn("Сделка не может быть осуществленна в связи с несовпадением валют")
  }

  if buyOrder.Status == enum.OrderStatusFilled  sellOrder.Status == enum.OrderStatusFilled {
    logger.Warn("Заказы уже завершены")
  }

  if buyOrder.Price < sellOrder.Price {
    logger.Info("Сделка не может быть совершена из за несовпадения цен")
    return
  }


  quantityTrade := min(buyOrder.Remaning(), sellOrder.Remaning())

  updatedBuyOrder, ok := storage.Update(buyID, modifiers.Mutate(quantityTrade))
  if !ok { logger.Error("Произошла ошибка при обновлении BuyOrder") }

  updatedSellOrder, ok := storage.Update(sellID, modifiers.Mutate(quantityTrade))
  if !ok { logger.Error("Произошла ошибка при обновлении SellOrder") }


  buyOrder, buyOK := storage.Get(buyID)
  sellOrder, sellOK := storage.Get(sellID)

  logger.Info("Заявки обновлены", "buy_order", updatedBuyOrder, "sell_order", updatedSellOrder)

  logger.Info("Сделка успешно проведена", 
    slog.Float64("quantity", quantityTrade),
    slog.Any("buy_order", updatedBuyOrder),
    slog.Any("sell_order", updatedSellOrder),
    trade1.Logvalue(),
  )

  fmt.Scanln()
}