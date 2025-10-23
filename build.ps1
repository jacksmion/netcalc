# 编译脚本
# 使用说明: 在项目根目录下运行此脚本

# 编译项目
go build -o netcalc.exe main.go

# 检查编译是否成功
if ($LASTEXITCODE -ne 0) {
    Write-Host "编译失败，请检查错误信息。"
    exit 1
}

Write-Host "编译成功，生成文件: netcalc.exe"
