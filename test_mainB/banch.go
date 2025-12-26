package main

import (
	"fmt"
	"testing"
)

func BenchmarkContainerAppend(b *testing.B) {
	container := NewContainer()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		container.AddElement("dataItem")
	}
}

func BenchmarkContainerRetrieve(b *testing.B) {
	container := NewContainer()
	for i := 0; i < 1000; i++ {
		container.AddElement("dataItem")
	}
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		_, _ = container.FetchElement(i % 1000) // Игнорируем ошибку в бенчмарке
	}
}

func BenchmarkChainPushBack(b *testing.B) {
	chain := NewUniChain()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		chain.AppendNode("dataItem")
	}
}

func BenchmarkDualChainPushBack(b *testing.B) {
	chain := NewBiChain()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		chain.AppendNode("dataItem")
	}
}

func BenchmarkPipeEnqueueDequeue(b *testing.B) {
	pipe := NewPipeline()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		pipe.EnqueueTask("dataItem")
		if i%2 == 0 {
			_, _ = pipe.DequeueTask() // Игнорируем ошибку в бенчмарке
		}
	}
}

func BenchmarkLIFOPushPop(b *testing.B) {
	lifo := NewLIFO()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		lifo.PushFrame("dataItem")
		if i%2 == 0 {
			_, _ = lifo.PopFrame() // Игнорируем ошибку в бенчмарке
		}
	}
}

func BenchmarkDictionaryInsert(b *testing.B) {
	dict := NewMapping()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		dict.StoreEntry(i, "dataItem")
	}
}

func BenchmarkDictionaryLookup(b *testing.B) {
	dict := NewMapping()
	for i := 0; i < 1000; i++ {
		dict.StoreEntry(i, "dataItem")
	}
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		_, _ = dict.FindEntry(i % 1000) // Игнорируем ошибку в бенчмарке
	}
}

func BenchmarkHierarchyInsert(b *testing.B) {
	hierarchy := NewHierarchy()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		hierarchy.AddNode("dataItem")
	}
}

func BenchmarkHierarchyFind(b *testing.B) {
	hierarchy := NewHierarchy()
	for i := 0; i < 1000; i++ {
		hierarchy.AddNode(string(rune('a' + i%26)))
	}
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		hierarchy.FindNode("z")
	}
}

// Бенчмарки кодирования/декодирования

func BenchmarkContainerJSONEncode(b *testing.B) {
	container := NewContainer()
	for i := 0; i < 1000; i++ {
		container.AddElement(fmt.Sprintf("dataItem%d", i))
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := container.EncodeJSON()
		if err != nil {
			b.Fatalf("EncodeJSON failed: %v", err)
		}
	}
}

func BenchmarkContainerBinaryEncode(b *testing.B) {
	container := NewContainer()
	for i := 0; i < 1000; i++ {
		container.AddElement(fmt.Sprintf("dataItem%d", i))
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := container.EncodeBinary()
		if err != nil {
			b.Fatalf("EncodeBinary failed: %v", err)
		}
	}
}

func BenchmarkContainerJSONDecode(b *testing.B) {
	container := NewContainer()
	for i := 0; i < 1000; i++ {
		container.AddElement(fmt.Sprintf("dataItem%d", i))
	}
	encoded, err := container.EncodeJSON()
	if err != nil {
		b.Fatalf("Setup failed: %v", err)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		newContainer := NewContainer()
		err := newContainer.DecodeJSON(encoded)
		if err != nil {
			b.Fatalf("DecodeJSON failed: %v", err)
		}
	}
}

func BenchmarkContainerBinaryDecode(b *testing.B) {
	container := NewContainer()
	for i := 0; i < 1000; i++ {
		container.AddElement(fmt.Sprintf("dataItem%d", i))
	}
	encoded, err := container.EncodeBinary()
	if err != nil {
		b.Fatalf("Setup failed: %v", err)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		newContainer := NewContainer()
		err := newContainer.DecodeBinary(encoded)
		if err != nil {
			b.Fatalf("DecodeBinary failed: %v", err)
		}
	}
}

func BenchmarkDictionaryJSONEncode(b *testing.B) {
	dict := NewMapping()
	for i := 0; i < 1000; i++ {
		dict.StoreEntry(i, fmt.Sprintf("dataItem%d", i))
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := dict.EncodeJSON()
		if err != nil {
			b.Fatalf("EncodeJSON failed: %v", err)
		}
	}
}

func BenchmarkDictionaryBinaryEncode(b *testing.B) {
	dict := NewMapping()
	for i := 0; i < 1000; i++ {
		dict.StoreEntry(i, fmt.Sprintf("dataItem%d", i))
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := dict.EncodeBinary()
		if err != nil {
			b.Fatalf("EncodeBinary failed: %v", err)
		}
	}
}

func BenchmarkHierarchyJSONEncode(b *testing.B) {
	hierarchy := NewHierarchy()
	for i := 0; i < 1000; i++ {
		hierarchy.AddNode(fmt.Sprintf("dataItem%d", i))
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := hierarchy.EncodeJSON()
		if err != nil {
			b.Fatalf("EncodeJSON failed: %v", err)
		}
	}
}

func BenchmarkHierarchyBinaryEncode(b *testing.B) {
	hierarchy := NewHierarchy()
	for i := 0; i < 1000; i++ {
		hierarchy.AddNode(fmt.Sprintf("dataItem%d", i))
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := hierarchy.EncodeBinary()
		if err != nil {
			b.Fatalf("EncodeBinary failed: %v", err)
		}
	}
}

func BenchmarkContainerStreamEncode(b *testing.B) {
	container := NewContainer()
	for i := 0; i < 1000; i++ {
		container.AddElement(fmt.Sprintf("dataItem%d", i))
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := container.StreamEncode()
		if err != nil {
			b.Fatalf("StreamEncode failed: %v", err)
		}
	}
}

func BenchmarkDictionaryStreamEncode(b *testing.B) {
	dict := NewMapping()
	for i := 0; i < 1000; i++ {
		dict.StoreEntry(i, fmt.Sprintf("dataItem%d", i))
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := dict.StreamEncode()
		if err != nil {
			b.Fatalf("StreamEncode failed: %v", err)
		}
	}
}

func BenchmarkHierarchyStreamEncode(b *testing.B) {
	hierarchy := NewHierarchy()
	for i := 0; i < 1000; i++ {
		hierarchy.AddNode(fmt.Sprintf("dataItem%d", i))
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := hierarchy.StreamEncode()
		if err != nil {
			b.Fatalf("StreamEncode failed: %v", err)
		}
	}
}

func BenchmarkParallelContainerInsert(b *testing.B) {
	container := NewContainer()
	b.ResetTimer()

	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			container.AddElement("parallelData")
		}
	})
}

func BenchmarkParallelDictionaryInsert(b *testing.B) {
	dict := NewMapping()
	b.ResetTimer()

	b.RunParallel(func(pb *testing.PB) {
		i := 0
		for pb.Next() {
			dict.StoreEntry(i, "parallelData")
			i++
		}
	})
}

func BenchmarkMemoryAllocation(b *testing.B) {
	b.ReportAllocs()
	
	for i := 0; i < b.N; i++ {
		container := NewContainer()
		for j := 0; j < 100; j++ {
			container.AddElement(fmt.Sprintf("tempData%d", j))
		}
	}
}