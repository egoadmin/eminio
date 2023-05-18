package main

import (
	"context"
	"fmt"
	"os"

	"github.com/gotomicro/ego"
	"github.com/gotomicro/ego/core/elog"
	"github.com/minio/minio-go/v7"

	"git.vectec.io/ego-component/eminio"
)

func main() {
	err := ego.New().Invoker(invokerMinio).Run()
	if err != nil {
		elog.Error("startup", elog.Any("err", err))
	}
}

func invokerMinio() error {
	comp := eminio.Load("minio").Build()
	ctx := context.Background()
	bucketName := "my-images"
	// 使用默认的region创建 bucket
	if err := comp.MakeBucket(ctx, bucketName, ""); err != nil {
		return fmt.Errorf("make bucket failed:%w", err)
	}
	// 查询所有的bucket
	buckets, err := comp.ListBuckets(ctx)
	if err != nil {
		return fmt.Errorf("list bucket failed:%w", err)
	}
	fmt.Printf("all buckets:%v\n", buckets)

	f, err := os.Open("index.html")
	if err != nil {
		return fmt.Errorf("put object failed:%w", err)
	}
	defer f.Close()

	fileStat, err := f.Stat()
	if err != nil {
		return fmt.Errorf("put object failed:%w", err)
	}

	_, err = comp.Client().PutObject(ctx, bucketName, f.Name(), f, fileStat.Size(), minio.PutObjectOptions{ContentType: "application/octet-stream"})
	if err != nil {
		return fmt.Errorf("put object failed:%w", err)
	}

	err = comp.Client().RemoveObject(ctx, bucketName, f.Name(), minio.RemoveObjectOptions{
		ForceDelete: true,
	})
	if err != nil {
		return fmt.Errorf("remove object failed:%w", err)
	}

	// 删除指定的bucket
	if err := comp.RemoveBucket(ctx, bucketName); err != nil {
		return fmt.Errorf("remove bucket failed:%w", err)
	}

	return nil
}
