package main

import (
	"go/token"
	"os"

	goinject "github.com/wanglinabc/instruction-inject"

	"github.com/dave/dst"
	"github.com/dave/dst/decorator"
)

var (
	logger goinject.Logger
)

type CustomModifier struct{}

// Modify implements the Modify method of the Modifier interface
func (cm *CustomModifier) Modify(f *dst.File, dec *decorator.Decorator, res *decorator.Restorer) *dst.File {
	logger.Printf("=== 开始打印 dst.File === \n")
	for _, decl := range f.Decls {
		switch decl := decl.(type) {
		case *dst.FuncDecl:
			logger.Printf("=== 开始打印函数 %s ===  \n", decl.Name.Name)
			injectFunc(decl)
		case *dst.GenDecl:
			logger.Printf("=== 开始打印 %s ===  \n", decl.Tok)
		}
	}
	return f
}

func injectFunc(funcDecl *dst.FuncDecl) {
	logger.Printf("func=%s path=%s \n", funcDecl.Name.Name, funcDecl.Name.Path)
	funcDecl.Body.List = append(funcDecl.Body.List, &dst.ExprStmt{
		X: &dst.CallExpr{
			Fun: &dst.Ident{
				Name: "Println",
				Path: "fmt", // 设置包路径，导入管理器会自动处理导入
			},
			Args: []dst.Expr{
				&dst.BasicLit{
					Kind:  token.STRING,
					Value: `"函数 ` + funcDecl.Name.Name + ` 被调用"`,
				},
			},
		},
	})
}
func main() {
	f, err := os.OpenFile("./compile.log", os.O_RDWR|os.O_CREATE|os.O_APPEND, 0666)
	if err != nil {
		panic(err)
	}
	logger = goinject.NewFileLog(f)
	defer f.Close()
	goinject.Inject(&CustomModifier{}, goinject.WithLogger(logger), goinject.WithDebug(), goinject.WithNoClear())
}
