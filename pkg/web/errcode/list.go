package errcode

/*
错误码统一为5位整数，前三位按照http状态码进行分组，后两位可根据业务细分从00到99。
http状态码参考： https://www.iana.org/assignments/http-status-codes/http-status-codes.xhtml
*/

var (
	ParamsInvalid = ErrCode{40000, "参数错误"} // 参数基本校验失败

	Unauthorized    = ErrCode{40100, "登录校验失效"}
	CaptchaExpired  = ErrCode{40101, "验证码过期"}
	CaptchaWrong    = ErrCode{40102, "验证码错误"}
	UserOrPwdWrong  = ErrCode{40103, "用户名或密码错误"}
	PasswordExpired = ErrCode{40104, "密码已过期"}
	AccountDisabled = ErrCode{40105, "账号不可用"}

	Forbidden      = ErrCode{40300, "禁止访问"}
	PermissionDeny = ErrCode{40301, "未分配该权限"}
	OperationDeny  = ErrCode{40302, "禁止操作该数据"}

	NotFound = ErrCode{40400, "记录未找到"} // 主键查询为空

	Conflict = ErrCode{40900, "提交冲突"} // 多人操作同一资源时，后提交者版本校验不通过

	EntityTooLarge = ErrCode{41300, "提交数据过大"}

	UnsupportedMediaType = ErrCode{41500, "不支持的媒体类型"}

	AssociatedIdInvalid = ErrCode{42201, "无效的参数"}   // 提交数据关联的ID无效
	UniqueKeyExist      = ErrCode{42202, "唯一标识已存在"} // 唯一标识已存在
	NeedModified        = ErrCode{42203, "数据未修改"}   // 数据应当修改而未修改
	CodeExpiredOrWrong  = ErrCode{42204, "临时凭证过期或已失效"}

	Locked = ErrCode{42300, "资源被锁定"} // 数据处于正在处理的中间状态

	TooManyRequests = ErrCode{42900, "请求过于频繁"} // 短时间内重复发起请求

	InternalServerError = ErrCode{50000, "系统繁忙"} // 服务器内部错误
	CommonServerError   = ErrCode{50001, "系统繁忙"} // 服务端通用错误

	BadGateway = ErrCode{50200, "网关响应错误"} // 外部接口响应错误

	ServiceUnavailable = ErrCode{50300, "服务暂不可用"} // 停服升级维护中

	GatewayTimeout = ErrCode{50400, "网关响应超时"} // 外部接口请求超时
)
