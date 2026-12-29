import 'package:flutter_test/flutter_test.dart';
import 'package:little_store_app/src/common/constants/api_constant.dart';
import 'package:little_store_app/src/common/patterns/result_pattern.dart';
import 'package:little_store_app/src/common/services/connection_service.dart';
import 'package:little_store_app/src/common/services/http_service.dart';
import 'package:little_store_app/src/features/cart/exceptions/cart_exception.dart';
import 'package:little_store_app/src/features/cart/repositories/cart_repository.dart';
import 'package:mocktail/mocktail.dart';

class MockConnectionService extends Mock implements ConnectionService {}

class MockHttpService extends Mock implements HttpService {}

void main() {
  late MockConnectionService mockConnection;
  late MockHttpService mockHttp;
  late CartRepositoryImpl repository;

  setUp(() {
    mockConnection = MockConnectionService();
    mockHttp = MockHttpService();
    repository = CartRepositoryImpl(
      connectionService: mockConnection,
      httpService: mockHttp,
    );
    when(() => mockConnection.checkConnection()).thenAnswer((_) async {});
  });

  test('getCart retorna carrinho quando online e API 200', () async {
    when(() => mockConnection.isConnected).thenReturn(true);
    when(() => mockHttp.getData(path: ApiConstant.cart)).thenAnswer(
      (_) async => (
        statusCode: 200,
        data: {
          'items': [
            {
              'id': 1,
              'productId': 10,
              'productName': 'Produto',
              'description': 'Desc',
              'unitPrice': 5.0,
              'quantity': 2,
              'lineTotal': 10.0,
            },
          ],
          'total': 10.0,
        },
        error: null,
      ),
    );

    final result = await repository.getCart();

    expect(result, isA<SuccessResult>());
    final cart = (result as SuccessResult).value;
    expect(cart.items, hasLength(1));
    expect(cart.total, 10.0);
  });

  test('getCart retorna erro quando offline', () async {
    when(() => mockConnection.isConnected).thenReturn(false);

    final result = await repository.getCart();

    expect(result, isA<ErrorResult>());
    final error = (result as ErrorResult).error as CartException;
    expect(error.toString(), contains('sem conexão'));
    verifyNever(() => mockHttp.getData(path: any(named: 'path')));
  });

  test('updateQuantity retorna sucesso em HTTP 200', () async {
    when(() => mockConnection.isConnected).thenReturn(true);
    when(
      () => mockHttp.putData(
        path: any(named: 'path'),
        body: any(named: 'body'),
      ),
    ).thenAnswer((_) async => (statusCode: 200, data: null, error: null));

    final result = await repository.updateQuantity(itemId: 3, quantity: 5);

    expect(result, isA<SuccessResult>());
    verify(
      () => mockHttp.putData(
        path: '${ApiConstant.cart}/items/3',
        body: {'quantity': 5},
      ),
    ).called(1);
  });

  test('removeItem retorna erro quando API falha', () async {
    when(() => mockConnection.isConnected).thenReturn(true);
    when(() => mockHttp.deleteData(path: any(named: 'path')))
        .thenAnswer((_) async => (statusCode: 500, data: null, error: 'err'));

    final result = await repository.removeItem(9);

    expect(result, isA<ErrorResult>());
    expect(
      (result as ErrorResult).error.toString(),
      contains('Falha ao remover'),
    );
  });
}
