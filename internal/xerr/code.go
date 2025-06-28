package xerr

//go:generate stringer -type Code -linecomment

type Code int

// success
const ErrSuccess Code = 0 // Success

// common err
const (
	ErrUnknown Code = iota + 100001 // 服务异常
	ErrParam                        // 参数错误
)

// user err
const (
	ErrUserNotFound          Code = iota + 200001 // 用户不存在
	ErrUserPasswordIncorrect                      // 用户密码错误
	ErrUserAlreadyExists                          // 用户已存在
	ErrUserNotLogin                               // 用户未登录
	ErrUserPermissionDenied                       // 用户权限不足
	ErrUserNotInClass                             // 用户不在班级中
)

// class err
const (
	ErrClassNotFound          Code = iota + 300001 // 班级不存在
	ErrClassAlreadyExists                          // 班级已存在
	ErrClassNameAlreadyExists                      // 班级名称已存在
)

// city err
const (
	ErrCityNotFound      Code = iota + 400001 // 城市不存在
	ErrCityAlreadyExists                      // 城市已存在
)

// score err
const (
	ErrScoreNotFound      Code = iota + 500001 // 成绩信息不存在
	ErrScoreAlreadyExists                      // 成绩信息已存在
)

// course err
const (
	ErrCourseNotFound      Code = iota + 600001 // 课程信息不存在
	ErrCourseAlreadyExists                      // 课程信息已存在
)

// teacher err
const (
	ErrTeacherNotFound      Code = iota + 700001 // 教师信息不存在
	ErrTeacherAlreadyExists                      // 教师信息已存在
)

// department err
const (
	ErrDepartmentNotFound      Code = iota + 800001 // 部门信息不存在
	ErrDepartmentAlreadyExists                      // 部门信息已存在
)

// teaching err
const (
	ErrTeachingNotFound Code = iota + 900001 // 授课信息不存在
)
