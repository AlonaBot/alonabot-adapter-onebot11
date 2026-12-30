package action

// GetGroupFileSystemInfoParams 请求当前群的文件数量和容量。
type GetGroupFileSystemInfoParams struct{}

// GroupFileSystem 保留实现端报告的群文件配额，空间单位为字节。
type GroupFileSystem struct {
	FileCount  *int64 `json:"file_count"`
	LimitCount *int64 `json:"limit_count"`
	UsedSpace  *int64 `json:"used_space"`
	TotalSpace *int64 `json:"total_space"`
}

// GetGroupRootFilesParams 指定根目录请求数量。
type GetGroupRootFilesParams struct {
	FileCount int `json:"file_count,omitempty" jsonschema:"NapCat 请求数量，省略时由服务端决定。SnowLuma 自行分页。"`
}

// GetGroupFilesByFolderParams 按目录 ID 查询当前群的直接子项。
type GetGroupFilesByFolderParams struct {
	FolderID  string `json:"folder_id" jsonschema:"照填当前群目录返回的 folder_id，勿填目录名。"`
	FileCount int    `json:"file_count,omitempty" jsonschema:"NapCat 请求数量，省略时由服务端决定。SnowLuma 自行分页。"`
}

// GroupFiles 保存本次返回的直接子项。缺失的列表为 nil，空数组表示该列表返回零项。
type GroupFiles struct {
	Files   []GroupFile   `json:"files"`
	Folders []GroupFolder `json:"folders"`
}

// GroupFile 保留同名文件的独立标识和上传信息。时间为 Unix 秒，大小为字节。
type GroupFile struct {
	GroupID       int64  `json:"group_id"`
	FileID        string `json:"file_id"`
	FileName      string `json:"file_name"`
	BusID         *int64 `json:"busid,omitempty"` // 取址和删除时连同文件 ID 原样传递。
	FileSize      int64  `json:"file_size"`
	UploadTime    int64  `json:"upload_time"`
	DeadTime      int64  `json:"dead_time"`
	ModifyTime    int64  `json:"modify_time"`
	DownloadTimes int64  `json:"download_times"`
	Uploader      int64  `json:"uploader"`
	UploaderName  string `json:"uploader_name"`
}

// GroupFolder 保存当前群的目录标识、创建人和最近上传记录。
type GroupFolder struct {
	GroupID          int64  `json:"group_id"`
	FolderID         string `json:"folder_id"`
	FolderName       string `json:"folder_name"`
	CreateTime       int64  `json:"create_time"`
	Creator          int64  `json:"creator"`
	CreatorName      string `json:"creator_name,omitempty"` // NapCat 使用 creator_name，SnowLuma 使用 create_name。
	CreateName       string `json:"create_name,omitempty"`
	TotalFileCount   *int64 `json:"total_file_count,omitempty"`
	LastUploadTime   int64  `json:"last_upload_time,omitempty"`
	LastUploader     int64  `json:"last_uploader,omitempty"`
	LastUploaderName string `json:"last_uploader_name,omitempty"`
}

// CreateGroupFileFolderParams 在当前群根目录创建文件夹。
type CreateGroupFileFolderParams struct {
	Name string `json:"name" jsonschema:"新文件夹的名称。"`
}

// CreatedGroupFolder 保留平台创建回执中的目录标识，供后续按 ID 操作。
type CreatedGroupFolder struct {
	Result    GroupFileReceipt `json:"result"`
	GroupItem struct {
		FolderInfo struct {
			FolderID   string `json:"folderId"`
			FolderName string `json:"folderName"`
		} `json:"folderInfo"`
	} `json:"groupItem"`
}

// MoveGroupFileParams 在同一群内移动文件，目录 ID 与文件 ID 均取自当前实现端。
type MoveGroupFileParams struct {
	FileID                 string `json:"file_id" jsonschema:"当前群文件列表返回的 file_id。"`
	CurrentParentDirectory string `json:"current_parent_directory" jsonschema:"当前目录 ID，根目录为 /。"`
	TargetParentDirectory  string `json:"target_parent_directory" jsonschema:"目标目录 ID，根目录为 /。"`
}

// RenameGroupFileParams 只修改指定文件的名称，不更改所在目录。
type RenameGroupFileParams struct {
	FileID                 string `json:"file_id" jsonschema:"当前群文件列表返回的 file_id。"`
	CurrentParentDirectory string `json:"current_parent_directory" jsonschema:"当前目录 ID，根目录为 /。"`
	NewName                string `json:"new_name" jsonschema:"新的文件名，不能是目录路径。"`
}

// GroupFileChange 保存实现端的明确确认；SnowLuma 移动文件成功时返回 null。
type GroupFileChange struct {
	OK bool `json:"ok"`
}

// DeleteGroupFolderParams 指定要删除的当前群文件夹。
type DeleteGroupFolderParams struct {
	FolderID string `json:"folder_id" jsonschema:"从当前群列表核实的 folder_id，删除可能同时移除目录内容。"`
}

// DeleteGroupFileParams 按当前群目录返回的标识删除单个文件。
type DeleteGroupFileParams struct {
	FileID string `json:"file_id" jsonschema:"从目标目录核实的 file_id，勿填文件名或下载地址。"`
	BusID  *int64 `json:"busid,omitempty" jsonschema:"照填同一文件的 busid，原值为 0 时保留，未提供时省略。"`
}

// GroupFileReceipt 保存实现端在 data 中报告的操作状态，空成功回执为 nil。
type GroupFileReceipt struct {
	RetCode    int    `json:"retCode"`
	RetMessage string `json:"retMsg"`
}

// DeletedGroupFile 保存 NapCat 的逐文件结果，SnowLuma 成功时返回 null。
type DeletedGroupFile struct {
	Result       int    `json:"result"`
	ErrorMessage string `json:"errMsg"`
	Transfer     struct {
		Result         GroupFileReceipt `json:"result"`
		SuccessFileIDs []string         `json:"successFileIdList"`
		FailedFileIDs  []string         `json:"failFileIdList"`
	} `json:"transGroupFileResult"`
}
