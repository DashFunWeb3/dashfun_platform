package service

import (
	"context"
	"fmt"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/pinpoint"
	"github.com/aws/aws-sdk-go-v2/service/pinpoint/types"
	"github.com/dashfun_web3/usercenter/internal/conf"
)

type PinPointService struct {
}

func NewPinPointService() *PinPointService {
	return &PinPointService{}
}

func (p *PinPointService) SendEmail(to, subject, body string) error {
	ctx := context.TODO()

	ppCfg := conf.LC().PinPoint

	cfg, err := config.LoadDefaultConfig(ctx,
		config.WithRegion("ca-central-1"),
		config.WithCredentialsProvider(
			aws.NewCredentialsCache(credentials.NewStaticCredentialsProvider(ppCfg.KeyId, ppCfg.Secret, "")),
		))
	if err != nil {
		return err
	}

	client := pinpoint.NewFromConfig(cfg)
	appID := "e8e5d28eceba4bf1b3b301de41f819d9"
	fromAddress := "Service<service@dashfun.games>"
	toAddress := to

	messageRequest := &types.MessageRequest{
		Addresses: map[string]types.AddressConfiguration{
			toAddress: {
				ChannelType: types.ChannelTypeEmail,
			},
		},
		MessageConfiguration: &types.DirectMessageConfiguration{
			EmailMessage: &types.EmailMessage{
				FromAddress: aws.String(fromAddress),
				SimpleEmail: &types.SimpleEmail{
					Subject: &types.SimpleEmailPart{
						Data: aws.String(subject),
					},
					HtmlPart: &types.SimpleEmailPart{
						Data: aws.String(body),
					},
				},
			},
		},
	}

	input := &pinpoint.SendMessagesInput{
		ApplicationId:  aws.String(appID),
		MessageRequest: messageRequest,
	}

	resp, err := client.SendMessages(ctx, input)
	if err != nil {
		return err
	}

	fmt.Printf("Message sent: %+v\n", resp)

	return nil
}

func (p *PinPointService) SendVerifyCode(to, code string) error {
	subject := "Your DashFun verification code"
	body := fmt.Sprintf(`
Hi there,<br/>
Your DashFun verification code is: <h2>%s</h2>  
Please enter this code within the next 5 minutes to verify your email address.<br/>
<br/><br/>
If you did not request this code, please ignore this email.<br/>
<br/><br/>
Thanks,  <br/>
The DashFun Team
`, code)
	return p.SendEmail(to, subject, body)
}

func (p *PinPointService) SendResetPasswordCode(to, code string) error {
	subject := "Your DashFun password reset code"
	body := fmt.Sprintf(`
Hi there,<br/>
Your DashFun password reset code is: <h2>%s</h2>	
Please enter this code within the next 5 minutes to reset your password.<br/>
<br/><br/>
If you did not request this code, please ignore this email.<br/>
<br/><br/>
Thanks,  <br/>
The DashFun Team	
`, code)
	return p.SendEmail(to, subject, body)
}
