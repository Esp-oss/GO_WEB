package middleware

import (
	"context"
	"net/http"
	"time"
)

type TimeoutMiddleware struct{
	Next http.Handler
}

func (tm TimeoutMiddleware)ServeHTTP(w http.ResponseWriter,r *http.Request){
	if tm.Next==nil{
		tm.Next =http.DefaultServeMux
		//默认处理器
	}

	//读取上下文
	ctx:=r.Context()

	//创建一个带有3秒超时的新上下文，原上下文会被继承
	//当超时达到时，会自动取消上下文
	//WithTimeout的参数是一个上下文，一个时间,返回一个上下文，一个Cancel函数
	ctx,cancel:=context.WithTimeout(ctx,3*time.Second)


	// 重要：确保在函数退出时调用cancel释放资源
	defer cancel()
	/*
	1.定时器资源
	每个带超时的上下文都会创建一个 time.Timer
	定时器占用系统资源，需要及时停止和垃圾回收
	2. 取消信号传播机制
	上下文使用树形结构维护取消关系
	cancel() 会遍历并通知所有子上下文取消
	这些内部数据结构需要清理
	3. 内存资源
	上下文对象本身及其相关的数据结构占用的内存
	如果不调用 cancel()，这些资源会一直保留直到超时到期
	4. goroutine 资源
	某些上下文实现可能启动后台goroutine来管理超时
	cancel() 会停止这些goroutine
	*/

	//将请求上下文更新为带超时的上下文
	r=r.WithContext(ctx)

	//创建一个无缓冲的通道，用于goroutine完成通知
	//struct{}类型不占用内存,适合仅作为信号使用
	ch :=make(chan struct{})

	//启动goroutine处理HTTP请求
	go func(){
		//调用下一个Handler
		tm.Next.ServeHTTP(w,r)
		//处理完成后，向通道发送完成信号
		//使用空结构体节省内存
		ch<-struct{}{}
	}()	//立即执行
	
	//使用select等待多个通道操作
	//要么等待请求正常完成,要么等待上下文超时
	/*
	如果ServeHTTP完成，那么ch管道收到一个信号。
	在后面的select中判断，如果ch内存储了信号那么说明ServeHTTP完成了，
	由于goroutine并行，如果计时器超时那么执行超时部分内容
	*/
	select {
	case <-ch:
		return
	case <-ctx.Done():
		w.WriteHeader(http.StatusRequestTimeout)
	}
	ctx.Done()

}