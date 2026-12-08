//go:build !windows

package localplanner

import "errors"

func openComparisonMemory(int)(func()(comparisonMemory,error),func(),error){
 return nil,nil,errors.New("Windows process counters unavailable")
}
