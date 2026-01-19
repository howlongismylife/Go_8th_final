package main

import (
	"database/sql"
	"math/rand"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	_ "modernc.org/sqlite"
)

var (
	randSource = rand.NewSource(time.Now().UnixNano())
	randRange  = rand.New(randSource)
)

func getTestParcel() Parcel {
	return Parcel{
		Client:    1000,
		Status:    ParcelStatusRegistered,
		Address:   "test",
		CreatedAt: time.Now().UTC().Format(time.RFC3339),
	}
}

func openTestDB(t *testing.T) *sql.DB {
	dbPath := filepath.Join(t.TempDir(), "tracker.db")
	db, err := sql.Open("sqlite", dbPath)
	assert.NoError(t, err)
	// инициализируем схему
	assert.NoError(t, InitDB(db))
	return db
}

func TestAddGetDelete(t *testing.T) {
	db := openTestDB(t)
	defer db.Close()

	store := NewParcelStore(db)
	parcel := getTestParcel()

	// add
	id, err := store.Add(parcel)
	assert.NoError(t, err)
	assert.True(t, id > 0)

	// get
	got, err := store.Get(id)
	assert.NoError(t, err)
	assert.Equal(t, parcel.Client, got.Client)
	assert.Equal(t, parcel.Status, got.Status)
	assert.Equal(t, parcel.Address, got.Address)
	assert.Equal(t, parcel.CreatedAt, got.CreatedAt)
	assert.Equal(t, id, got.Number)

	// delete
	err = store.Delete(id)
	assert.NoError(t, err)

	// проверяем, что получить нельзя
	_, err = store.Get(id)
	assert.Error(t, err)
}

func TestSetAddress(t *testing.T) {
	db := openTestDB(t)
	defer db.Close()

	store := NewParcelStore(db)
	parcel := getTestParcel()

	// add
	id, err := store.Add(parcel)
	assert.NoError(t, err)

	// set address
	newAddress := "new test address"
	err = store.SetAddress(id, newAddress)
	assert.NoError(t, err)

	// check
	got, err := store.Get(id)
	assert.NoError(t, err)
	assert.Equal(t, newAddress, got.Address)
}

func TestSetStatus(t *testing.T) {
	db := openTestDB(t)
	defer db.Close()

	store := NewParcelStore(db)
	parcel := getTestParcel()

	// add
	id, err := store.Add(parcel)
	assert.NoError(t, err)

	// set status
	err = store.SetStatus(id, ParcelStatusSent)
	assert.NoError(t, err)

	// check
	got, err := store.Get(id)
	assert.NoError(t, err)
	assert.Equal(t, ParcelStatusSent, got.Status)
}

func TestGetByClient(t *testing.T) {
	db := openTestDB(t)
	defer db.Close()

	store := NewParcelStore(db)

	parcels := []Parcel{
		getTestParcel(),
		getTestParcel(),
		getTestParcel(),
	}
	parcelMap := map[int]Parcel{}

	client := randRange.Intn(10_000_000)
	parcels[0].Client = client
	parcels[1].Client = client
	parcels[2].Client = client

	for i := 0; i < len(parcels); i++ {
		id, err := store.Add(parcels[i])
		assert.NoError(t, err)
		assert.True(t, id > 0)

		parcels[i].Number = id
		parcelMap[id] = parcels[i]
	}

	storedParcels, err := store.GetByClient(client)
	assert.NoError(t, err)
	assert.Len(t, storedParcels, len(parcels))

	for _, parcel := range storedParcels {
		added, ok := parcelMap[parcel.Number]
		assert.True(t, ok, "parcel not found in map")
		assert.Equal(t, added, parcel)
	}
}
