package mmpayment

const (
    //NoErrCode : No Error code is set
    NoErrCode = 0
    //StatusWaitingPayment : Waiting payment status
    StatusWaitingPayment = 1
    //StatusWaitingVerification : Waiting verification status
    StatusWaitingVerification = 2
    //StatusChallenge : Challenge status
    StatusChallenge = 3
    //StatusFailed : Failed status
    StatusFailed = 4
    //StatusSuccess : Success payment status
    StatusSuccess = 5
    //StatusCanceled : Canceled status
    StatusCanceled = 6
    //StatusRefund : Refund status
    StatusRefund = 7
    //PartialPayment : Partial Payment status
    PartialPayment = 8
    //StatusOK : Response ok
    StatusOK = "ok"
    //StatusNOK : Response not ok
    StatusNOK = "nok"
)

var (
    domainMap = map[string]string{
        "list_payment":   "/v1/methods",                   //GET
        "check_status":   "/v1/status/:order_id?detail=1", //GET
        "create_payment": "/v1/create",                    //POST
    }
)

var (
    //ErrMessage : Payment related error message
    ErrMessage = map[string]map[string]string{
        "unavailable_service": {
            "id": "Maaf payment sedang tidak aktif, mohon mencoba beberapa saat lagi",
            "en": "Sorry, Payment Service currently not available, please try again in a moment",
        },
        "invalid_response": {
            "id": "Terjadi kesalahan pada payment",
            "en": "Invalid payment response",
        },
        "unidentified_request": {
            "id": "Permintaan layanan payment yang tidak teridentifikasi",
            "en": "Unidentified payment service request",
        },
    }
)
