package ksql

type IndexInterface interface {
	SqlInterface
	Type(typ IndexType) IndexInterface
	Index(name string) IndexInterface
	Algorithm(alg IndexAlg) IndexInterface
	On(table string) IndexInterface
	Column(name string, length int, order Order) IndexInterface
	Express(express string, order Order) IndexInterface
	BlockSize(size string) IndexInterface
	WithParser(parserName string) IndexInterface
	Comment(comment string) IndexInterface
	Visible() IndexInterface
	Invisible() IndexInterface
	EngineAttribute(attr string) IndexInterface
	SecondaryEngineAttribute(attr string) IndexInterface
	AlgorithmOption(option IndexAlgOption) IndexInterface
	LockOption(option IndexLockOption) IndexInterface
}

type LogFileGroupInterface interface {
	SqlInterface
	LogFileGroup(name string) LogFileGroupInterface
	UndoFile(file string) LogFileGroupInterface
	InitialSize(size string) LogFileGroupInterface
	UndoBufferSize(size string) LogFileGroupInterface
	RedoBufferSize(size string) LogFileGroupInterface
	NodeGroupId(nodegroupId string) LogFileGroupInterface
	Wait() LogFileGroupInterface
	Comment(comment string) LogFileGroupInterface
	Engine(engine string) LogFileGroupInterface
	Alter() LogFileGroupInterface
}

type ServOptKey string

const (
	Serv_Opt_Key_Host ServOptKey = "HOST"
)

const (
	Serv_Opt_Key_Database ServOptKey = "DATABASE"
)

const (
	Serv_Opt_Key_User ServOptKey = "USER"
)

const (
	Serv_Opt_Key_Password ServOptKey = "PASSWORD"
)

const (
	Serv_Opt_Key_Socket ServOptKey = "SOCKET"
)

const (
	Serv_Opt_Key_Owner ServOptKey = "OWNER"
)

const (
	Serv_Opt_Key_Port ServOptKey = "PORT"
)

type ServerInterface interface {
	SqlInterface
	Server(name string) ServerInterface
	WrapperName(wrapperName string) ServerInterface
	Option(key ServOptKey, val string) ServerInterface
	Alter() ServerInterface
}

type SrsAttr string

const (
	Srs_Attr_Name SrsAttr = "NAME"
)

const (
	Srs_Attr_Definition SrsAttr = "DEFINITION"
)

const (
	Srs_Attr_Description SrsAttr = "DESCRIPTION"
)

type SpatialReferenceSystemInterface interface {
	SqlInterface
	Replace() SpatialReferenceSystemInterface
	IfNotExists() SpatialReferenceSystemInterface
	Srid(srid uint32) SpatialReferenceSystemInterface
	Atrribute(key SrsAttr, value string) SpatialReferenceSystemInterface
	Organization(value string, identified uint32) SpatialReferenceSystemInterface
}
