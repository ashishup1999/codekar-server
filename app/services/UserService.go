package services

import (
	"codekar/app/db"
	"codekar/app/models"
)

func GetProfilesByNameService(name string, pageNo int64, pgSize int64) models.ProfilesResp {
	var resp models.ProfilesResp
	profiles, err := db.GetProfilesByName(name, pageNo, pgSize)
	if err != nil {
		resp.Status = "ERROR"
		resp.Message = "DB_ERROR"
		return resp
	}
	resp.Profiles = profiles
	resp.Status = "SUCCESS"
	resp.Message = "PROFILES_FETCHED"
	return resp
}

func ConnectionReqService(sender string, reciever string) models.StatusResp {
	var resp models.StatusResp
	err := db.ConnectionReqs(sender, reciever)
	if err != nil {
		resp.Status = "ERROR"
		resp.Message = "DB_ERROR"
		return resp
	}
	resp.Status = "SUCCESS"
	resp.Message = "CONNECTION_REQUEST_SENT"
	return resp
}

func GetAllConnectionReqsService(userName string) models.AllConnReqsResp {
	var resp models.AllConnReqsResp
	connReqs, profileImg, err := db.GetAllConnectionReqs(userName)
	resp.ProfileImg = profileImg
	if err != nil {
		resp.Status = "ERROR"
		resp.Message = "DB_ERROR"
		return resp
	}
	resp.Status = "SUCCESS"
	resp.Message = "REQUESTS_FETCHED"
	resp.ConnectionReqs = connReqs
	return resp
}

func ConnectionStatusService(sender string, reciever string) models.StatusResp {
	var resp models.StatusResp
	msg, err := db.ConnectionStatus(sender, reciever)
	if err != nil {
		resp.Status = "ERROR"
		resp.Message = "DB_ERROR"
		return resp
	}
	resp.Status = "SUCCESS"
	resp.Message = msg
	return resp
}

func RejectConnectionReqService(reciever string, sender string) models.StatusResp {
	var resp models.StatusResp
	err := db.RejectConnectionReqs(reciever, sender)
	if err != nil {
		resp.Status = "ERROR"
		resp.Message = "DB_ERROR"
		return resp
	}
	resp.Status = "SUCCESS"
	resp.Message = "CONNECTION_REQUEST_REJECTED"
	return resp
}

func AddConnection(reciever string, sender string) models.StatusResp {
	var resp models.StatusResp
	err := db.AddUserConnections(reciever, sender)
	if err != nil {
		resp.Status = "ERROR"
		resp.Message = "DB_ERROR"
		return resp
	}
	resp.Status = "SUCCESS"
	resp.Message = "CONNECTION_ADDED_SUCCESSFULY"
	return resp
}

func RemoveConnection(reciever string, sender string) models.StatusResp {
	var resp models.StatusResp
	err := db.RemoveUserConnection(reciever, sender)
	if err != nil {
		resp.Status = "ERROR"
		resp.Message = "DB_ERROR"
		return resp
	}
	resp.Status = "SUCCESS"
	resp.Message = "CONNECTION_REMOVED_SUCCESSFULY"
	return resp
}

func GetConnectionsByUser(userName string) models.ConnectionsResponse {
	var resp models.ConnectionsResponse
	conns, err := db.GetConnectionsByUser(userName)
	if err != nil {
		resp.Status = "ERROR"
		resp.Message = "DB_ERROR"
		return resp
	}
	resp.Status = "SUCCESS"
	resp.Message = "CONNECTION_FETCHED_SUCCESSFULY"
	resp.Connections = conns
	return resp
}

func GetUserInfo(userName string) models.UserMetaResp {
	var resp models.UserMetaResp
	validUsername, err := db.UserExistsByUsername(userName)
	if !validUsername {
		resp.Status = "ERROR"
		resp.Message = "USER_DOES_NOT_EXISTS"
		return resp
	} else if err != nil {
		resp.Status = "ERROR"
		resp.Message = "DB_ERROR"
		return resp
	}
	resp, err = db.GetUserInfo(userName)
	if err != nil {
		resp.Status = "ERROR"
		resp.Message = "DB_ERROR"
		return resp
	}
	resp.Status = "SUCCESS"
	resp.Message = "USER_INFO_FETCHED_SUCCESSFULY"
	return resp
}

func DeleteWbService(wbId string) models.UpdateProjResp {
	err := db.DeleteWb(wbId)
	if err != nil {
		resp := models.UpdateProjResp{
			Status:  "ERROR",
			Message: "DB_ERROR",
		}
		return resp
	}
	return models.UpdateProjResp{
		Status:  "SUCCESS",
		Message: "WB_DELETED_SUCCESSFULY",
	}
}

func UpdateUserDetailsService(req models.EditUserReq) models.StatusResp {
	msg, err := db.UpdateUserDetails(req)
	if err != nil {
		resp := models.StatusResp{
			Status:  "ERROR",
			Message: "DB_ERROR",
		}
		return resp
	}
	return models.StatusResp{
		Status:  "SUCCESS",
		Message: msg,
	}
}

func UpdateProfilePictureService(userName string, base64_str string) models.StatusResp {
	msg, err := db.UpdateProfilePicture(userName, base64_str)
	if err != nil {
		resp := models.StatusResp{
			Status:  "ERROR",
			Message: "DB_ERROR",
		}
		return resp
	}
	return models.StatusResp{
		Status:  "SUCCESS",
		Message: msg,
	}
}
