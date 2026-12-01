package auction

import (
	"context"
	"fullcycle-auction_go/internal/entity/auction_entity"
	"os"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func TestCreateAuction_ClosesAutomatically(t *testing.T) {
	t.Setenv("AUCTION_INTERVAL", "2s")

	url := os.Getenv("MONGODB_URL")
	if url == "" {
		url = "mongodb://admin:admin@localhost:27017/?authSource=admin"
	}

	ctx := context.Background()
	client, err := mongo.Connect(ctx, options.Client().ApplyURI(url))
	if err != nil {
		t.Fatal(err)
	}
	db := client.Database("auctions_test")
	defer db.Drop(ctx)

	repo := NewAuctionRepository(db)

	a, _ := auction_entity.CreateAuction("Notebook", "Eletronicos",
		"Notebook em ótimo estado de uso", auction_entity.Used)
	if err := repo.CreateAuction(ctx, a); err != nil {
		t.Fatal(err)
	}

	got, _ := repo.FindAuctionById(ctx, a.Id)
	if got.Status != auction_entity.Active {
		t.Fatalf("esperava Active, veio %v", got.Status)
	}

	time.Sleep(3 * time.Second)

	got, _ = repo.FindAuctionById(ctx, a.Id)
	if got.Status != auction_entity.Completed {
		t.Fatalf("esperava Completed, veio %v", got.Status)
	}
}