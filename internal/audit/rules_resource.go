package audit

import "go/ast"

// closeReceiver returns the receiver of a `x.Close()` call.
func closeReceiver(c *ast.CallExpr) (string, bool) {
	sel, ok := c.Fun.(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != "Close" {
		return "", false
	}
	id, ok := sel.X.(*ast.Ident)
	if !ok {
		return "", false
	}
	return id.Name, true
}

// hasMethodCall reports whether n contains a call to recv.method.
func hasMethodCall(n ast.Node, recv, method string) bool {
	if n == nil {
		return false
	}
	found := false
	ast.Inspect(n, func(x ast.Node) bool {
		if found {
			return false
		}
		call, ok := x.(*ast.CallExpr)
		if !ok {
			return true
		}
		sel, ok := call.Fun.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		if id, ok := sel.X.(*ast.Ident); ok && id.Name == recv && sel.Sel.Name == method {
			found = true
		}
		return !found
	})
	return found
}

// checkScannerLoop flags `for sc.Scan()` when the function never checks sc.Err():
// a read error ends the loop exactly like the end of the input.
func (v *visitor) checkScannerLoop(f *ast.ForStmt) {
	call, ok := f.Cond.(*ast.CallExpr)
	if !ok {
		return
	}
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != "Scan" {
		return
	}
	id, ok := sel.X.(*ast.Ident)
	if !ok {
		return
	}
	if !hasMethodCall(v.enclosingFunc(), id.Name, "Err") {
		v.add("SCANNER_ERR_UNCHECKED", SevWarn, v.line(f), "for "+id.Name+".Scan() without "+id.Name+".Err(): a read error silently ends the loop")
	}
}

// checkWaitGroupAdd flags wg.Add inside the goroutine when the outer function
// waits on the same WaitGroup: Wait can return before Add runs.
func (v *visitor) checkWaitGroupAdd(lit *ast.FuncLit) {
	outer := v.enclosingFunc()
	if outer == nil {
		return
	}
	ast.Inspect(lit.Body, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		sel, ok := call.Fun.(*ast.SelectorExpr)
		if !ok || sel.Sel.Name != "Add" {
			return true
		}
		id, ok := sel.X.(*ast.Ident)
		if !ok {
			return true
		}
		if hasMethodCall(outer, id.Name, "Wait") {
			v.add("WG_ADD_IN_GOROUTINE", SevError, v.fset.Position(call.Pos()).Line, id.Name+".Add inside the goroutine races with "+id.Name+".Wait(); call Add before starting it")
		}
		return true
	})
}
