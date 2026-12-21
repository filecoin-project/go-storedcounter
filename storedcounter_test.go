package storedcounter_test

import (
	"context"
	"testing"

	"github.com/ipfs/go-datastore"
	"github.com/stretchr/testify/require"

	"github.com/filecoin-project/go-storedcounter"
)

func TestStoredCounter(t *testing.T) {
	ds := datastore.NewMapDatastore()

	t.Run("test two instances with same data store and key count together", func(t *testing.T) {
		key := datastore.NewKey("counter")
		sc1 := storedcounter.New(ds, key)
		next, err := sc1.Next()
		require.NoError(t, err)
		require.Equal(t, next, uint64(0))

		sc2 := storedcounter.New(ds, key)
		next, err = sc2.Next()
		require.NoError(t, err)
		require.Equal(t, next, uint64(1))

		next, err = sc1.Next()
		require.NoError(t, err)
		require.Equal(t, next, uint64(2))

		next, err = sc2.Next()
		require.NoError(t, err)
		require.Equal(t, next, uint64(3))
	})

	t.Run("test two instances with same data store but different keys count seperate", func(t *testing.T) {

		key1 := datastore.NewKey("counter 1")
		key2 := datastore.NewKey("counter 2")

		sc1 := storedcounter.New(ds, key1)
		next, err := sc1.Next()
		require.NoError(t, err)
		require.Equal(t, next, uint64(0))

		sc2 := storedcounter.New(ds, key2)
		next, err = sc2.Next()
		require.NoError(t, err)
		require.Equal(t, next, uint64(0))

		next, err = sc1.Next()
		require.NoError(t, err)
		require.Equal(t, next, uint64(1))

		next, err = sc2.Next()
		require.NoError(t, err)
		require.Equal(t, next, uint64(1))
	})
}

func TestStoredCounterCorruptValueReturnsError(t *testing.T) {
	ds := datastore.NewMapDatastore()
	key := datastore.NewKey("corrupt-counter")
	// Write a truncated/invalid uvarint (continuation bit set with no terminating byte).
	if err := ds.Put(context.Background(), key, []byte{0x80}); err != nil {
		t.Fatal(err)
	}
	sc := storedcounter.New(ds, key)
	if _, err := sc.Next(); err == nil {
		t.Fatalf("expected error for corrupt uvarint in datastore, got nil")
	}

	// Write an overflowing uvarint (>10 bytes with continuation bits set).
	if err := ds.Put(context.Background(), key, []byte{0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x01}); err != nil {
		t.Fatal(err)
	}
	if _, err := sc.Next(); err == nil {
		t.Fatalf("expected error for overflowing uvarint in datastore, got nil")
	}
}
