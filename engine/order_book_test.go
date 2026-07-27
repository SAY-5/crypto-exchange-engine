package engine

import "testing"

// A single order on a fresh, empty book should rest without panicking.
func TestProcessFirstOrder(t *testing.T) {
	book := OrderBook{
		BuyOrders:  make([]Order, 0, 4),
		SellOrders: make([]Order, 0, 4),
	}
	book.Process(Order{Amount: 10, Price: 100, ID: "o1", Side: 1})
	if len(book.BuyOrders) != 1 {
		t.Fatalf("expected order to rest on the book, got %d buy orders", len(book.BuyOrders))
	}

	book2 := OrderBook{
		BuyOrders:  make([]Order, 0, 4),
		SellOrders: make([]Order, 0, 4),
	}
	book2.Process(Order{Amount: 10, Price: 100, ID: "o2", Side: 0})
	if len(book2.SellOrders) != 1 {
		t.Fatalf("expected order to rest on the book, got %d sell orders", len(book2.SellOrders))
	}
}

// Multiple resting sells followed by a crossing buy should fill in price priority.
func TestProcessCrossingBuy(t *testing.T) {
	book := OrderBook{
		BuyOrders:  make([]Order, 0, 4),
		SellOrders: make([]Order, 0, 4),
	}
	book.Process(Order{Amount: 10, Price: 102, ID: "s1", Side: 0})
	book.Process(Order{Amount: 10, Price: 101, ID: "s2", Side: 0})
	book.Process(Order{Amount: 10, Price: 100, ID: "s3", Side: 0})

	trades := book.Process(Order{Amount: 35, Price: 102, ID: "b1", Side: 1})
	if len(trades) != 3 {
		t.Fatalf("expected 3 trades, got %d", len(trades))
	}
	if len(book.BuyOrders) != 1 || book.BuyOrders[0].Amount != 5 {
		t.Fatalf("expected 5-lot residual buy order to rest, got %+v", book.BuyOrders)
	}
}
