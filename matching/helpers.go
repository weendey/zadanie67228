package matching
import(
	"financialExchange/enum"
)
const eps = 1e-9

func CanMatch(sellorder, buyOrder *enum.Order) error{

	if buyOrder.Symbo != sellorder.Symbo{
		return ErrSymbo
	}

	if buyOrder.Status == enum.OrderStatusFilled || sellorder.Status == enum.OrderStatusFilled{
		return ErrInactiveOrder
	}
	if buyOrder.Price < sellorder.Price{
		return ErrPriceNotCrossed
	}
	if sellorder.Remaining() <= eps || buyOrder.Remaining() <= eps{
		return ErrNothingToFill
	}

	return nil
}