# Circular-line metro service simulator

Runtime for concurrency and distribution, A.Y. 2025/26.

Exercise:
Realize a circular-line metro service simulator
- With M > 1 integer, train stations along a circular line
- With N > M integer, commuters, who forever revolve around one and the same duty cycle
- With one train T with capacity C < N (no prebooking)
- With the following duty cycle for commuters
    1. Go from home to nearest train station
    2. Catch first possible train service home2work
    3. Get off the train and go to work (and work there as due)
    4. Go from work to nearest train station
    5. Catch first possible train service work2home
    6. Get off the train and go home (and rest there as allowed)

# Solution overview

![](simulation.gif)

# How to run the simulator

```bash
go get .
go run main.go -m 10 -n 30 -c 15
```
