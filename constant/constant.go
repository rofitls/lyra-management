package constant

type RoleTypeStruct struct {
	Global      string
	TenantSuper string
	TenantAdmin string
}

var RoleType = RoleTypeStruct{
	Global:      "GLOBAL_SUPERADMIN",
	TenantSuper: "TENANT_SUPERADMIN",
	TenantAdmin: "TENANT_ADMIN",
}

var AllowedRoleTypes = []string{
	RoleType.Global,
	RoleType.TenantSuper,
	RoleType.TenantAdmin,
}

func IsValidRoleType(roleType string) bool {
	for _, r := range AllowedRoleTypes {
		if r == roleType {
			return true
		}
	}
	return false
}

// Success
const SuccessFetch = " Fetched Successfully"
const SuccessSaved = " Saved Successfully"
const SuccessUpload = " Upload Successfully"
const SuccessDelete = " Delete Successfully"
const SuccessUpdate = " Update Successfully"
const SuccessActive = "Activated Successfully"
const SuccessInactive = "Inactivated Successfully"

// Error
const ErrorNotFound = " Not Found"
const ErrorAlreadyExist = " Already Exist"
const ErrorFailedStartTransaction = "Failed To Start Transaction"
const ErrorTransactionPanic = "Transaction Panic"
const ErrorTransactionFailed = "Transaction Failed"
const ErrorFailedCommitTransaction = "Failed To Commit Transaction"
const OnlyGlobalSuperadminCanAccess = "Only global superadmin can access"
const OnlyGlobalSuperadminCanCreate = "Only global superadmin can create"

// Modul
const TenantConst = "Tenant"
const RoleConst = "Role"
const UserConst = "User"
const LovConst = "Lov"
const FooterConst = "Footer"
const NewsConst = "News"
const BrandConst = "Brand"
const CategoryConst = "Category"
const ProductConst = "Product"
const GalleryConst = "Gallery"
const HeroConst = "Hero"

// Status
const ActiveConst = "active"
const InactiveConst = "inactive"

const NewsTypeConst = "news"
const BrandTypeConst = "brand"
const ProductTypeConst = "product"
const HeroTypeConst = "hero"
