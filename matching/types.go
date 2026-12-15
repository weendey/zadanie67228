package matching

import (
  "errors"
)

var(
  ErrSymbo = errors.New("Сделка не может быть совершена из за несовпадения валют")
  ErrInactiveOrder = errors.New("Один из заказов уже неактивен")
  ErrPriceNotCrossed = errors.New("Сделка не может быть совершена из за несовпадения цен")
  ErrNothingToFill = errors.New("Remeaning слишком мал для исполнения сделки")
)