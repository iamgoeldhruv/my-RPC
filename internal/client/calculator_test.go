package client
import "errors"

type CalculatorArgs struct {
    A int `json:"a"`
    B int `json:"b"`
}

type Calculator struct{}

func (c *Calculator) Add(args *CalculatorArgs)(int ,error){
	return args.A+args.B,nil
}
func (c *Calculator) Subtract(args *CalculatorArgs)(int ,error){
	return args.A-args.B,nil
}
func (c *Calculator) Multiply(args *CalculatorArgs)(int ,error){
	return args.A*args.B,nil
}
func (c *Calculator) Divide(args *CalculatorArgs)(int ,error){
	if args.B==0{
		 return 0, errors.New("division by zero")
	}
	return args.A/args.B,nil
}
