/*Closure API REQUEST CONTROL*/
/*

suppose we have an api endpoint that allows a maximum of 3 request per user
once a user make 3 request further request are blocked
*/
package main
import (
	"fmt"
	"time"
)

func rateLimiter(maxRequests int,duration time.Duration) func() bool{
	requestCount:=0
	lastReset:=time.Now()

	return func () bool{
		now:=time.Now()
		if now.Sub(lastReset)>duration{
			//reset the request counter after the time limit
			fmt.Println("got it")
			lastReset=now
			requestCount=0
		}
		if requestCount< maxRequests{
			requestCount++
			return true  //request allowed
		}
		return false //request blocked
	}
}



func userRequester(){
	userRequest:=rateLimiter(10,5*time.Second) // allow 3 request per 5 seconds

	//simulating user requests

	for i:=1;i<=11;i++{
		if userRequest(){
			fmt.Println("Request",i,"✔️ Allowed")
		}else{
			fmt.Println("Request",i,"❌ Blocked (rate limit exceed)")
		}
		time.Sleep(1* time.Second)
	}

}
